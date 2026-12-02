// SPDX-FileCopyrightText: Copyright (c) 2026 NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

use carbide_utils::test_support::test_meter::TestMeter;
use futures_util::FutureExt;
use model::machine::nic_firmware::{NicFirmwareExecutionOptions, NicFirmwarePlatform};
use rpc::forge;

use super::*;
use crate::machine_update_manager::MachineUpdateManager;
use crate::tests::common::api_fixtures::create_managed_host_with_config;

/// Follow a real operator's card selection through discovery, the update manager,
/// authenticated Scout polls and reports, and the saved post-update baseline.
#[crate::sqlx_test]
async fn discovery_applies_selected_card_bundle(pool: sqlx::PgPool) {
    Box::pin(run_discovery(pool)).await;
}

async fn run_discovery(pool: sqlx::PgPool) {
    let mut config = get_config();
    config.ewethers_config = None;
    config.firmware_global.nic_firmware_updates_enabled = true;
    let env = create_test_env_with_overrides(pool, TestEnvOverrides::with_config(config)).await;
    let host = create_managed_host_with_config(
        &env,
        model::test_support::ManagedHostConfig {
            expected_state: ManagedHostState::HostInit {
                machine_state: MachineState::Discovered {
                    skip_reboot_wait: false,
                },
            },
            ..env.managed_host_config()
        },
    )
    .await;

    let id = *host.id;
    let card = fixtures::target();
    let mut before = device(&card);
    before.fw_version_current = "0.9.0".into();
    before.fw_version_running = Some("0.9.0".into());
    inventory(&env, id, vec![before.clone()]).await;
    env.api
        .create_nic_firmware_profile(Request::new(forge::CreateNicFirmwareProfileRequest {
            id: "east-west".into(),
            config: Some(forge::NicFirmwareProfileConfig {
                entries: vec![card.resolution.entry.clone().into()],
            }),
        }))
        .await
        .unwrap();
    env.api
        .set_machine_nic_firmware_config(Request::new(forge::SetMachineNicFirmwareConfigRequest {
            machine_id: Some(id.into()),
            if_version_match: Some(host.host().rpc_machine().await.version),
            action: Some(forge::set_machine_nic_firmware_config_request::Action::Clear(())),
            card_selections: Some(forge::NicFirmwareCardSelections {
                selections: vec![forge::NicFirmwareCardSelection {
                    selector: Some(forge::NicFirmwareCardSelector {
                        identity: Some(forge::nic_firmware_card_selector::Identity::BaseMac(
                            before.base_mac.clone(),
                        )),
                    }),
                    profile_id: "east-west".into(),
                }],
            }),
        }))
        .await
        .unwrap();

    let host_before = machine(&env, id).await;
    let dmi = host_before.status.hardware_info.unwrap().dmi_data.unwrap();
    let mut policy = (*env.config).clone();
    policy
        .machine_updater
        .max_concurrent_machine_updates_absolute = Some(1);
    policy
        .machine_updater
        .max_concurrent_machine_updates_percent = None;
    policy.firmware_global.autoupdate = false;
    policy
        .dpu_config
        .dpu_nic_firmware_reprovision_update_enabled = false;
    policy.firmware_global.nic_firmware_platforms = vec![NicFirmwarePlatform {
        sys_vendor: dmi.sys_vendor,
        product_name: dmi.product_name,
        part_number: before.part_number.clone(),
        psid: before.psid.clone(),
        options: NicFirmwareExecutionOptions {
            verify_version: true,
            verify_image: false,
            activation: NicFirmwareActivation::CardReset {
                reset_level: 3,
                post_reset_verify_timeout_seconds: None,
                post_reset_verify_retry_interval_seconds: None,
            },
        },
    }];
    let meter = TestMeter::default();
    let manager = MachineUpdateManager::new(
        env.pool.clone(),
        std::sync::Arc::new(policy),
        meter.meter(),
        env.api.work_lock_manager_handle.clone(),
        None,
        env.api.instrumentation.clone(),
    );

    // The first report predates this discovery request. Scout must collect again.
    host.host().reboot_completed().await;
    // Drain the profile-change wake so this permit proves the committed state transition.
    let _ = env.api.machine_update_wakeup.notified().now_or_never();
    env.run_machine_state_controller_iteration_without_requeue()
        .await;
    assert!(matches!(
        machine(&env, id).await.state.value,
        ManagedHostState::CheckingNicFirmware { .. }
    ));
    assert!(
        env.api
            .machine_update_wakeup
            .notified()
            .now_or_never()
            .is_some()
    );
    manager.run_single_iteration().await.unwrap();
    assert!(matches!(
        action_with_site_cache_support(&env, id, true).await,
        fac::Action::MlxDeviceInfoReport(_)
    ));
    // Earlier profile writes can also wake the manager. Consume that notification
    // so this assertion specifically exercises the committed Scout inventory.
    let _ = env.api.machine_update_wakeup.notified().now_or_never();
    // Inventory includes the attached DPU on its own slot and the separate selected NIC.
    let iface = host_before
        .status
        .interfaces
        .iter()
        .find(|i| i.attached_dpu_machine_id.is_some())
        .unwrap();
    let dpu = pb::MlxDeviceInfo {
        pci_name: "0000:fe:00.0".into(),
        base_mac: iface.mac_address.to_string(),
        device_type: "BlueField".into(),
        ..before.clone()
    };
    // Reprovisioning runs from Ready. Its reservation must let this host finish
    // NIC preparation even when it occupies the site's only update slot.
    env.api
        .trigger_host_reprovisioning(Request::new(forge::HostReprovisioningRequest {
            machine_id: Some(host.id),
            mode: forge::host_reprovisioning_request::Mode::Set.into(),
            initiator: forge::UpdateInitiator::AdminCli.into(),
        }))
        .await
        .unwrap();
    let queued_at = machine(&env, id)
        .await
        .host_reprovision_requested
        .unwrap()
        .requested_at;
    let devices = vec![dpu, before];
    let accepted_at = inventory(&env, id, devices.clone()).await;
    assert!(
        env.api
            .machine_update_wakeup
            .notified()
            .now_or_never()
            .is_some()
    );
    // An administrator can inspect live Scout output without overwriting the
    // inventory that Core is about to use to choose a physical card.
    let (sender, mut requests) =
        crate::tests::mlx_device_report::scout_connection(&env.api, id.into(), Some(id.into()))
            .await
            .unwrap();
    crate::tests::mlx_device_report::live_report(
        &env.api,
        id.into(),
        &sender,
        &mut requests,
        pb::MlxDeviceReport {
            timestamp: Some((accepted_at + chrono::Duration::seconds(1)).into()),
            devices: vec![devices[0].clone()],
            ..Default::default()
        },
    )
    .await;
    // A delayed empty report is acknowledged and cannot replace the selected card or wake Core.
    env.api
        .publish_mlx_device_report(authenticated(
            pb::PublishMlxDeviceReportRequest {
                report: Some(pb::MlxDeviceReport {
                    timestamp: Some((accepted_at - chrono::Duration::seconds(1)).into()),
                    ..Default::default()
                }),
            },
            id.into(),
        ))
        .await
        .unwrap();
    assert!(
        env.api
            .machine_update_wakeup
            .notified()
            .now_or_never()
            .is_none()
    );
    let saved = machine(&env, id)
        .await
        .status
        .mlx_device_observation
        .unwrap();
    assert_eq!(saved.observed_at, accepted_at);
    assert_eq!(saved.devices.len(), 2);
    manager.run_single_iteration().await.unwrap();
    // A poll that loaded the plan before an admin command reserved the host must
    // see that command after its contact write acquires the same host row.
    let token = uuid::Uuid::new_v4();
    let owner = model::hardware_dispatch::HardwareDispatchOwner::MlxAdmin {
        machine_id: id.into(),
        command: model::hardware_dispatch::MlxAdminCommand::Lock,
    };
    let mut writer = env.pool.txn_begin().await.unwrap();
    db::hardware_dispatch::begin(&mut writer, token, &owner)
        .await
        .unwrap();
    let pid = sqlx::query_scalar::<_, i32>("SELECT pg_backend_pid()")
        .fetch_one(writer.as_mut())
        .await
        .unwrap();
    let mut poll = Box::pin(action_with_site_cache_support(&env, id, true));
    tokio::select! {
        _ = &mut poll => panic!("poll escaped the pending hardware command transaction"),
        _ = wait_for_blocked_query(&env.pool, pid, "UPDATE machines SET last_scout_contact_time") => {}
    }
    writer.commit().await.unwrap();
    assert!(matches!(poll.await, fac::Action::Noop(_)));
    let mut txn = env.pool.txn_begin().await.unwrap();
    assert!(
        db::hardware_dispatch::settle(&mut txn, id, token, &owner)
            .await
            .unwrap()
    );
    txn.commit().await.unwrap();
    assert!(matches!(
        action_with_site_cache_support(&env, id, true).await,
        fac::Action::MlxDeviceInfoReport(_)
    ));
    // A host reboot while waiting invalidates the previously collected inventory.
    // Both the public Scout action and the manager wait for the new boot's report.
    let before_reboot = inventory(&env, id, devices.clone()).await;
    host.host().reboot_completed().await;
    assert!(
        machine(&env, id)
            .await
            .status
            .last_reboot_time
            .is_some_and(|boot| boot > before_reboot)
    );
    assert!(matches!(
        action_with_site_cache_support(&env, id, true).await,
        fac::Action::MlxDeviceInfoReport(_)
    ));
    manager.run_single_iteration().await.unwrap();
    let ManagedHostState::CheckingNicFirmware { preparation } = machine(&env, id).await.state.value
    else {
        panic!("inventory from before a boot cannot authorize a NIC update")
    };
    assert!(preparation.targets.is_empty());
    assert!(matches!(
        preparation.diagnostic,
        Some(model::machine::nic_firmware::NicFirmwarePreparationDiagnostic::Waiting(_))
    ));
    let accepted_at = inventory(&env, id, devices.clone()).await;
    manager.run_single_iteration().await.unwrap();
    // A different live card at the requested PCI function invalidates only the
    // read-only plan. Scout can collect the host again and resume this request.
    let fac::Action::MlxAction(preflight) = action_with_site_cache_support(&env, id, true).await
    else {
        panic!("expected the requested card's lockdown status query");
    };
    let [action] = preflight.device_actions.as_slice() else {
        panic!("expected one preflight card")
    };
    assert_eq!(action.pci_name, card.pci_name);
    let Some(fac::mlx_device_action::Command::Lockdown(request)) = &action.command else {
        panic!("expected a lockdown command");
    };
    assert!(matches!(
        request.request,
        Some(fac::mlx_device_lockdown::Request::Status(_))
    ));
    let mut swapped = lockdown_observation(
        request,
        &card,
        LockdownResult::Error("NIC does not match the expected device".into()),
    );
    // Production Scout leaves the unexpected card's identity out of its report.
    swapped.device_info = None;
    // A valid error from a previous poll cannot discard the current candidate.
    let pending = machine(&env, id).await;
    let mut stale = swapped.clone();
    stale
        .lockdown_result
        .as_mut()
        .unwrap()
        .controller_state_version = host_before.state.version.to_string();
    publish(&env, id, stale).await;
    let unchanged = machine(&env, id).await;
    assert_eq!(unchanged.state.version, pending.state.version);
    assert_eq!(unchanged.state.value, pending.state.value);
    publish(&env, id, swapped).await;
    let ManagedHostState::CheckingNicFirmware { preparation } = machine(&env, id).await.state.value
    else {
        panic!("a changed card cannot be admitted");
    };
    assert!(preparation.targets.is_empty());
    assert_eq!(preparation.retry_inventory_after, Some(accepted_at));
    assert!(matches!(
        action_with_site_cache_support(&env, id, true).await,
        fac::Action::MlxDeviceInfoReport(_)
    ));
    inventory(&env, id, devices).await;
    manager.run_single_iteration().await.unwrap();
    report_lockdown(&env, id, &card, status(&card, false)).await;
    manager.run_single_iteration().await.unwrap();
    let admitted = operation(&env, id).await;
    let [target] = admitted.targets.as_slice() else {
        panic!("only the selected card may be flashed")
    };
    // A force-delete collision must leave the admitted owner and cached artifacts reachable.
    let deletion = env
        .api
        .admin_force_delete_machine(Request::new(forge::AdminForceDeleteMachineRequest {
            host_query: id.to_string(),
            ..Default::default()
        }))
        .await
        .unwrap_err();
    assert_eq!(deletion.code(), tonic::Code::FailedPrecondition);
    assert!(deletion.message().contains("NIC firmware"));
    assert_eq!(operation(&env, id).await, admitted);
    assert_eq!(target.selector, card.selector);
    assert_eq!(target.resolution.profile_id.to_string(), "east-west");
    assert_eq!(target.resolution.entry, card.resolution.entry);
    assert_eq!(
        target.resolution.scope,
        model::nic_firmware::NicFirmwareSelectionScope::Card
    );

    // The update must still complete after a fresh Core processor starts with new updates disabled.
    let recovery = create_test_env_with_overrides(
        env.pool.clone(),
        TestEnvOverrides {
            config: Some(Box::new({
                let mut config = get_config();
                config.ewethers_config = None;
                config
            })),
            ..TestEnvOverrides::no_network_segments()
        },
    )
    .await;
    let fac::mlx_device_action::Command::ObserveFirmwareUpdate(observe) =
        command(action_with_site_cache_support(&recovery, id, true).await)
    else {
        panic!("a restarted Core must identify the saved operation before submission");
    };
    assert_eq!(observe.operation_id, admitted.operation_id);
    publish(&recovery, id, missing(&admitted, target, "helper")).await;
    recovery
        .run_machine_state_controller_iteration_without_requeue()
        .await;
    report_lockdown(&recovery, id, target, status(target, false)).await;
    recovery
        .run_machine_state_controller_iteration_without_requeue()
        .await;
    // A saved update can predate a newly reported DPU mapping. Make the data
    // link identify the selected card, then check the actual poll before restoring it.
    let selected_mac: mac_address::MacAddress = device(target).base_mac.parse().unwrap();
    sqlx::query("UPDATE machine_interfaces SET mac_address=$2 WHERE id=$1")
        .bind(iface.id)
        .bind(selected_mac)
        .execute(&env.pool)
        .await
        .unwrap();
    assert!(matches!(
        command(action_with_site_cache_support(&recovery, id, true).await),
        fac::mlx_device_action::Command::ObserveFirmwareUpdate(_)
    ));
    assert!(
        machine(&recovery, id)
            .await
            .status
            .nic_firmware_baseline
            .unwrap()
            .pending_firmware_write
            .is_none()
    );
    sqlx::query("UPDATE machine_interfaces SET mac_address=$2 WHERE id=$1")
        .bind(iface.id)
        .bind(iface.mac_address)
        .execute(&env.pool)
        .await
        .unwrap();
    let fac::mlx_device_action::Command::UpdateFirmware(update) =
        command(action_with_site_cache_support(&recovery, id, true).await)
    else {
        panic!("expected a firmware submission")
    };
    assert_eq!(
        update.profile.unwrap().flash_spec.unwrap().firmware_url,
        card.resolution.entry.image.url.as_str()
    );
    // The submit reply must arrive after the restoration duty has committed.
    let dirty = machine(&recovery, id)
        .await
        .status
        .nic_firmware_baseline
        .unwrap();
    assert_eq!(
        dirty.restoration_targets.as_slice(),
        std::slice::from_ref(&target.selector)
    );
    assert!(dirty.qualification_required);
    // Rediscovery can repeat an existing link while a burn is authorized. A
    // different association must wait for that operation to finish.
    let dpu_id = MachineId::from(iface.attached_dpu_machine_id.unwrap());
    let mut linking = env.pool.txn_begin().await.unwrap();
    db::machine_interface::associate_interface_with_dpu_machine(&iface.id, &dpu_id, &mut linking)
        .await
        .unwrap();
    sqlx::query("UPDATE machine_interfaces SET attached_dpu_machine_id=NULL WHERE id=$1")
        .bind(iface.id)
        .execute(&mut *linking)
        .await
        .unwrap();
    assert!(
        matches!(db::machine_interface::associate_interface_with_dpu_machine(&iface.id, &dpu_id, &mut linking).await,
        Err(db::DatabaseError::FailedPrecondition(message)) if message.contains("updating NIC firmware"))
    );
    linking.rollback().await.unwrap();
    publish(
        &recovery,
        id,
        observation(
            &admitted,
            target,
            FirmwareResult::Receipt(complete(&admitted, target).into()),
        ),
    )
    .await;
    recovery
        .run_machine_state_controller_iteration_without_requeue()
        .await;
    // Preserve the spelling from MFT while verifying the same physical PCI function.
    let mut confirmed = device(target);
    confirmed.pci_name = target.pci_name.trim_start_matches("0000:").into();
    let observed_at = inventory(&recovery, id, vec![confirmed]).await;
    recovery
        .run_machine_state_controller_iteration_without_requeue()
        .await;
    // A later inventory during lockdown restoration cannot erase the accepted evidence.
    let mut incomplete = device(target);
    incomplete.fw_version_running = None;
    inventory(&recovery, id, vec![incomplete]).await;
    report_lockdown(&recovery, id, target, status(target, false)).await;
    recovery
        .run_machine_state_controller_iteration_without_requeue()
        .await;

    let after = machine(&env, id).await;
    let baseline = after
        .status
        .nic_firmware_baseline
        .expect("persist confirmed card");
    let [approved] = baseline.cards.as_slice() else {
        panic!("exactly one card was confirmed")
    };
    assert_eq!(approved.selector, card.selector);
    assert_eq!(
        baseline.checked_cards.as_slice(),
        std::slice::from_ref(&card.selector)
    );
    assert_eq!(approved.resolution, target.resolution);
    assert_eq!(approved.observed_at, observed_at);
    assert!(matches!(
        after.state.value,
        ManagedHostState::HostInit {
            machine_state: MachineState::WaitingForPlatformConfiguration { retry_count: 0 },
        }
    ));

    // Re-enter Discovered after platform setup to finish the original qualification.
    // Then model a later release returning to the same state with the rollout enabled.
    assert!(
        baseline.initial_discovery
            && baseline.preparation_checked
            && baseline.qualification_required
    );
    assert!(baseline.restoration_targets.is_empty());
    let mut qualified = baseline;
    qualified.checked_cards.clear();
    qualified.initial_discovery = false;
    qualified.preparation_checked = false;
    qualified.qualification_required = false;
    // The card matched before the platform reboot. Hold back the new
    // inventory while the disabled processor tries to release the host.
    inventory(&recovery, id, vec![device(target)]).await;
    host.host().reboot_completed().await;
    for (processor, first_check) in [(&recovery, true), (&env, false)] {
        let mut txn = env.pool.txn_begin().await.unwrap();
        db::machine::update_state(
            &mut txn,
            &id,
            &ManagedHostState::HostInit {
                machine_state: MachineState::Discovered {
                    skip_reboot_wait: true,
                },
            },
        )
        .await
        .unwrap();
        txn.commit().await.unwrap();
        processor
            .run_machine_state_controller_iteration_without_requeue()
            .await;
        if first_check {
            let held = machine(&env, id).await;
            assert!(matches!(
                held.state.value,
                ManagedHostState::CheckingNicFirmware { .. }
            ));
            assert!(
                held.status
                    .nic_firmware_baseline
                    .unwrap()
                    .qualification_required
            );
            assert!(matches!(
                action_with_site_cache_support(&recovery, id, true).await,
                fac::Action::MlxDeviceInfoReport(_)
            ));
            inventory(&recovery, id, vec![device(target)]).await;
            let recovery_manager = MachineUpdateManager::new(
                recovery.pool.clone(),
                recovery.config.clone(),
                meter.meter(),
                recovery.api.work_lock_manager_handle.clone(),
                None,
                recovery.api.instrumentation.clone(),
            );
            recovery_manager.run_single_iteration().await.unwrap();
            recovery
                .run_machine_state_controller_iteration_without_requeue()
                .await;
        }
        let returned = machine(&env, id).await;
        assert_eq!(returned.state.value, ManagedHostState::Ready);
        assert_eq!(
            returned.status.nic_firmware_baseline.as_ref(),
            Some(&qualified)
        );
        let queued = returned.host_reprovision_requested.unwrap();
        assert_eq!(queued.requested_at, queued_at);
        assert!(queued.started_at.is_none());
    }

    // Ready has no outstanding inventory request. An empty Scout report here
    // must leave the approved control inventory and scheduler untouched.
    let previous = machine(&env, id)
        .await
        .status
        .mlx_device_observation
        .unwrap();
    let _ = env.api.machine_update_wakeup.notified().now_or_never();
    let error = env
        .api
        .publish_mlx_device_report(authenticated(
            pb::PublishMlxDeviceReportRequest {
                report: Some(pb::MlxDeviceReport {
                    machine_id: Some(id.into()),
                    timestamp: Some(Utc::now().into()),
                    ..Default::default()
                }),
            },
            id.into(),
        ))
        .await
        .unwrap_err();
    assert_eq!(error.code(), tonic::Code::InvalidArgument);
    assert_eq!(
        machine(&env, id)
            .await
            .status
            .mlx_device_observation
            .unwrap(),
        previous
    );
    assert!(
        env.api
            .machine_update_wakeup
            .notified()
            .now_or_never()
            .is_none()
    );

    // Once qualification releases this host, the next Ready pass services the
    // original reprovision request by starting its configured UEFI upload.
    env.run_machine_state_controller_iteration_without_requeue()
        .await;
    let serviced = machine(&env, id).await;
    assert_eq!(
        serviced.host_reprovision_requested.unwrap().requested_at,
        queued_at
    );
    assert_eq!(
        serviced.status.nic_firmware_baseline.as_ref(),
        Some(&qualified)
    );
    assert!(
        matches!(
            serviced.state.value,
            ManagedHostState::HostReprovision {
                reprovision_state: model::machine::HostReprovisionState::WaitingForUpload {
                    firmware_type: model::firmware::FirmwareComponentType::Uefi,
                    ..
                },
                ..
            }
        ),
        "expected the configured UEFI upload, got {:?}",
        serviced.state.value
    );
}

/// If DPU discovery identifies the selected card before the first hardware change,
/// the controller can stop without sending a restoration command to that DPU.
#[crate::sqlx_test]
async fn first_supervisor_observation_cannot_relock_a_newly_identified_dpu(pool: sqlx::PgPool) {
    let env = environment(pool).await;
    let host = create_managed_host(&env).await;
    let id = *host.id;
    let mut op = fixtures::operation();
    op.purpose = NicFirmwarePurpose::Baseline {
        continuation: NicFirmwareBaselineContinuation::InitialPreparation {
            skip_reboot_wait: true,
        },
    };
    let snapshot = machine(&env, id).await;
    let dpu_mac = snapshot
        .status
        .interfaces
        .iter()
        .find(|i| i.attached_dpu_machine_id.is_some())
        .unwrap()
        .mac_address;
    op.targets[0].selector = NicFirmwareCardSelector::Mac(dpu_mac);
    seed(&env, id, op.clone()).await;
    inventory(&env, id, vec![device(&op.targets[0])]).await;
    env.run_machine_state_controller_iteration_without_requeue()
        .await;

    let stopped = operation(&env, id).await;
    assert!(
        matches!(stopped.phase, NicFirmwarePhase::Failed { ref reason }
        if reason.contains("managed DPU"))
    );
    assert_eq!(stopped.targets, op.targets);
    assert_eq!(
        machine(&env, id).await.status.nic_firmware_baseline,
        snapshot.status.nic_firmware_baseline
    );
    assert!(matches!(
        action_with_site_cache_support(&env, id, true).await,
        fac::Action::Noop(_)
    ));
}

/// Operators can decommission a host before NIC work starts or after it fails
/// safely. The request cannot interrupt hardware work or erase restoration debt.
#[crate::sqlx_test]
async fn decommission_during_initial_nic_preparation(pool: sqlx::PgPool) -> eyre::Result<()> {
    use model::hardware_dispatch::{HardwareDispatchOwner, MlxAdminCommand};
    use model::machine::DecommissioningState;
    use model::machine::nic_firmware::{NicFirmwareBaseline, NicFirmwarePreparation};
    use model::test_support::ManagedHostConfig;

    use crate::test_support::fixture_config::ManagedHostConfigExt;
    use crate::tests::machine_states::create_zero_dpu_test_env_with_overrides;

    let env = create_zero_dpu_test_env_with_overrides(pool, TestEnvOverrides::default()).await;
    let mut active = fixtures::operation();
    active.purpose = NicFirmwarePurpose::Baseline {
        continuation: NicFirmwareBaselineContinuation::InitialPreparation {
            skip_reboot_wait: true,
        },
    };
    active.phase = NicFirmwarePhase::UpdatingFirmware { target_index: 0 };
    active.targets[0].supervisor_instance_id = Some("test-supervisor".into());
    let baseline = NicFirmwareBaseline {
        restoration_targets: vec![active.targets[0].selector.clone()],
        qualification_required: true,
        ..Default::default()
    };
    let mut failed = active.clone();
    failed.phase = NicFirmwarePhase::Failed {
        reason: "firmware verification failed".into(),
    };
    failed.validate()?;
    let checking = NicFirmwarePreparation {
        skip_reboot_wait: true,
        requested_at: Utc::now(),
        retry_inventory_after: None,
        preflight_inventory_received_at: None,
        diagnostic: None,
        targets: vec![],
        observed_dispatch: None,
    };
    for state in [
        // A valid terminal initial failure can yield directly to decommission.
        ManagedHostState::NicFirmwareUpdating { operation: failed },
        // Checking has no firmware slot; an independent hardware dispatch can still be pending.
        ManagedHostState::CheckingNicFirmware {
            preparation: checking,
        },
    ] {
        let host = create_managed_host_with_config(&env, ManagedHostConfig::zero_dpu()).await;
        let id = *host.id;
        let request = || {
            Request::new(forge::DecommissionManagedHostRequest {
                machine_id: Some(host.id),
            })
        };
        let mut txn = env.db_txn().await;
        db::nic_firmware::preparation::store_baseline(&mut txn, id, &baseline).await?;
        txn.commit().await?;

        if matches!(state, ManagedHostState::NicFirmwareUpdating { .. }) {
            // Immediately before terminal failure, the same request must be rejected.
            seed(&env, id, active.clone()).await;
            let before = machine(&env, id).await;
            let err = env
                .api
                .decommission_managed_host(request())
                .await
                .unwrap_err();
            assert_eq!(err.code(), Code::FailedPrecondition);
            let denied = machine(&env, id).await;
            assert!(!denied.decommission_requested);
            assert_eq!(denied.state.version, before.state.version);
            assert_eq!(denied.state.value, before.state.value);
            assert_eq!(
                denied.status.nic_firmware_baseline.as_ref(),
                Some(&baseline)
            );
        }

        let mut txn = env.db_txn().await;
        db::machine::update_state(&mut txn, &id, &state).await?;
        let owner = HardwareDispatchOwner::MlxAdmin {
            machine_id: id.into(),
            command: MlxAdminCommand::ConfigSet,
        };
        let dispatch = if matches!(state, ManagedHostState::CheckingNicFirmware { .. }) {
            let token = uuid::Uuid::new_v4();
            assert_eq!(
                db::hardware_dispatch::begin(&mut txn, token, &owner).await?,
                Some(id)
            );
            Some(token)
        } else {
            None
        };
        txn.commit().await?;
        env.api.decommission_managed_host(request()).await?;
        let requested = machine(&env, id).await;
        assert!(requested.decommission_requested);
        assert_eq!(requested.state.value, state);

        if let Some(token) = dispatch {
            // Exercise the controller's incomplete-topology recovery boundary.
            // The normal zero-DPU snapshot later in this same case can retire.
            let mut incomplete = host.snapshot(&mut env.db_reader()).await;
            let interface = incomplete
                .host_snapshot
                .status
                .interfaces
                .first_mut()
                .unwrap();
            interface.attached_dpu_machine_id =
                Some(model::test_support::machine_snapshot::dpu_machine_id(0));
            let mut services = env.machine_state_handler_services();
            let mut metrics = MachineMetrics::default();
            let mut writes = DbWriteBatch::new();
            let mut ctx = StateHandlerContext {
                deadline: tokio::time::Instant::now()
                    + services
                        .site_config
                        .machine_state_controller
                        .controller
                        .max_object_handling_time,
                services: &mut services,
                metrics: &mut metrics,
                pending_db_writes: &mut writes,
            };
            let outcome = env
                .machine_state_handler
                .handle_object_state(&id, &mut incomplete, &state, &mut ctx)
                .await?;
            assert!(
                matches!(outcome, StateHandlerOutcome::Wait { reason, .. } if reason == "waiting for associated DPU snapshots before decommission")
            );
            // A newly attached DPU must also meet the BFB install requirement
            // before its teardown starts, even if the original RPC saw no DPUs.
            let mut unsupported = model::test_support::machine_snapshot::dpu_machine(0);
            unsupported
                .network_status_observation
                .as_mut()
                .unwrap()
                .observed_at = Utc::now();
            unsupported.status.bmc_info.firmware_version = Some("23.10".into());
            let dpu_id = unsupported.id;
            incomplete.dpu_snapshots.push(unsupported);
            let outcome = env
                .machine_state_handler
                .handle_object_state(&id, &mut incomplete, &state, &mut ctx)
                .await?;
            assert!(matches!(outcome, StateHandlerOutcome::Wait { reason, .. }
                if reason.contains(&dpu_id.to_string()) && reason.contains("23.10") && reason.contains("BFB")));
            let retained = machine(&env, id).await;
            assert!(retained.decommission_requested);
            assert_eq!(retained.state.version, requested.state.version);
            env.run_machine_state_controller_iteration_without_requeue()
                .await;
            let waiting = machine(&env, id).await;
            assert!(matches!(waiting.controller_state_outcome,
                Some(PersistentStateHandlerOutcome::Wait { reason, .. })
                    if reason == "waiting for the host to be free for decommission"));
            assert!(waiting.decommission_requested);
            assert_eq!(waiting.state.version, requested.state.version);
            assert_eq!(
                waiting.status.nic_firmware_baseline.as_ref(),
                Some(&baseline)
            );
            let mut txn = env.db_txn().await;
            assert!(db::hardware_dispatch::settle(&mut txn, id, token, &owner).await?);
            txn.commit().await?;
        }
        env.run_machine_state_controller_iteration_without_requeue()
            .await;
        let retiring = machine(&env, id).await;
        assert_eq!(
            retiring.state.value,
            ManagedHostState::Decommissioning {
                decommissioning_state: DecommissioningState::SuppressingSiteExplorer,
            }
        );
        assert!(!retiring.decommission_requested);
        assert_eq!(
            retiring.status.nic_firmware_baseline.as_ref(),
            Some(&baseline)
        );
    }
    Ok(())
}
