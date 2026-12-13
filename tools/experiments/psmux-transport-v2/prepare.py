#!/usr/bin/env python3
"""Prepare ADR-0097 candidate from the fixed compact source, in a fresh tree."""
import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import subprocess

HERE = Path(__file__).resolve().parent
MODULES = {
    "../psmux-program-observation/program_observation.rs": "crates/vt100-psmux/src/program_observation.rs",
    "../psmux-program-observation/program_observation_tests.rs": "crates/vt100-psmux/src/program_observation_tests.rs",
    "run_shell_completion.rs": "src/run_shell_completion.rs",
    "run_shell_collect_tests.rs": "src/run_shell_collect_tests.rs",
    "run_shell_jobs.rs": "src/run_shell_jobs.rs",
    "run_shell_collect.rs": "src/run_shell_collect.rs",
    "run_shell_pipe_unix.rs": "src/run_shell_pipe_unix.rs",
    "run_shell_pipe_windows.rs": "src/run_shell_pipe_windows.rs",
    "run_shell_native_tests.rs": "src/run_shell_native_tests.rs",
    "native_overlay.rs": "src/native_overlay.rs",
    "popup_capture_tests.rs": "src/popup_capture_tests.rs",
    "native_popup.rs": "src/native_popup.rs",
    "popup_storage_tests.rs": "src/popup_storage_tests.rs",
    "metadata_producer.rs": "src/metadata_producer.rs",
    "metadata_native_tests.rs": "src/metadata_native_tests.rs",
    "control_snapshot_reply.rs": "src/control_snapshot_reply.rs",
    "legacy_state_tests.rs": "src/legacy_state_tests.rs",
    "fast_view.rs": "src/fast_view.rs",
    "legacy_state.rs": "src/legacy_state.rs",
    "legacy_copy.rs": "src/legacy_copy.rs",
    "fast_view_tests.rs": "src/fast_view_tests.rs",
    "legacy_layout.rs": "src/legacy_layout.rs",
    "legacy_freeze.rs": "src/legacy_freeze.rs",
    "legacy_layout_tests.rs": "src/legacy_layout_tests.rs",
    "typed_layout.rs": "src/typed_layout.rs",
    "typed_layout_tests.rs": "src/typed_layout_tests.rs",
    "render_search.rs": "src/render_search.rs",
    "render_search_probe.rs": "src/render_search_probe.rs",
    "render_search_tests.rs": "src/render_search_tests.rs",
    "preview_capture.rs": "src/preview_capture.rs",
    "preview_budget.rs": "src/preview_budget.rs",
    "preview_budget_tests.rs": "src/preview_budget_tests.rs",
    "render_native.rs": "src/render_native.rs",
    "render_native_probe.rs": "src/render_native_probe.rs",
    "render_native_tests.rs": "src/render_native_tests.rs",
    "render_tabs.rs": "src/render_tabs.rs",
    "render_budget.rs": "src/render_budget.rs",
    "render_budget_native_tests.rs": "src/render_budget_native_tests.rs",
    "format_background.rs": "src/format_background.rs",
    "background_cache_native_tests.rs": "src/background_cache_native_tests.rs",
    "default_listing.rs": "src/default_listing.rs",
    "default_listing_native_tests.rs": "src/default_listing_native_tests.rs",
    "process_observer_tests.rs": "crates/portable-pty-psmux/src/win/process_observer_tests.rs",
    "format_native_tests.rs": "src/format_native_tests.rs",
    "format_process_tests.rs": "src/format_process_tests.rs",
    "format_native.rs": "src/format_native.rs",
    "format_process.rs": "src/format_process.rs",
    "format_process_windows.rs": "src/format_process_windows.rs",
    "sync_hold_tests.rs": "src/sync_hold_tests.rs",
    "format_values.rs": "src/format_values.rs",
    "format_values_tests.rs": "src/format_values_tests.rs",
    "listing_io.rs": "src/listing_io.rs",
    "listing_io_tests.rs": "src/listing_io_tests.rs",
    "command_client.rs": "src/command_client.rs",
    "legacy_format.rs": "src/legacy_format.rs",
    "legacy_format_tests.rs": "src/legacy_format_tests.rs",
    "format_expansion.rs": "src/format_expansion.rs",
    "format_task.rs": "src/format_task.rs",
    "format_task_fault.rs": "src/format_task_fault.rs",
    "format_task_native_tests.rs": "src/format_task_native_tests.rs",
    "format_task_context.rs": "src/format_task_context.rs",
    "format_task_topology.rs": "src/format_task_topology.rs",
    "format_task_rpc.rs": "src/format_task_rpc.rs",
    "format_task_search.rs": "src/format_task_search.rs",
    "format_shell.rs": "src/format_shell.rs",
    "format_shell_unix.rs": "src/format_shell_unix.rs",
    "format_shell_windows.rs": "src/format_shell_windows.rs",
    "format_context.rs": "src/format_context.rs",
    "format_context_local.rs": "src/format_context_local.rs",
    "format_context_tests.rs": "src/format_context_tests.rs",
    "format_eval_frame.rs": "src/format_eval_frame.rs",
    "format_lock.rs": "src/format_lock.rs",
    "format_trim.rs": "src/format_trim.rs",
    "format_replace.rs": "src/format_replace.rs",
    "format_replace_tests.rs": "src/format_replace_tests.rs",
    "format_operator_native_tests.rs": "src/format_operator_native_tests.rs",
    "format_text.rs": "src/format_text.rs",
    "native_payload_contract_tests.rs": "src/native_payload_contract_tests.rs",
    "legacy_paste_native_tests.rs": "src/legacy_paste_native_tests.rs",
    "native_legacy_paste.rs": "src/native_legacy_paste.rs",
    "native_byte_batch.rs": "src/native_byte_batch.rs",
    "native_byte_batch_contract_tests.rs": "src/native_byte_batch_contract_tests.rs",
    "control_format_result.rs": "src/control_format_result.rs",
    "format_budget.rs": "src/format_budget.rs",
    "format_allocation_probe.rs": "src/format_allocation_probe.rs",
    "format_budget_native_tests.rs": "src/format_budget_native_tests.rs",
    "transport_input_main.rs": "src/transport_input_main.rs",
    "native_resize_job.rs": "src/native_resize_job.rs",
    "native_resize_plan.rs": "src/native_resize_plan.rs",
    "native_resize_fairness_native_tests.rs": "src/native_resize_fairness_native_tests.rs",
    "native_resize_lifecycle_native_tests.rs": "src/native_resize_lifecycle_native_tests.rs",
    "transport_capture_source.rs": "src/transport_capture_source.rs",
    "transport_main_deferred.rs": "src/transport_main_deferred.rs",
    "transport_capture_fairness_native_tests.rs": "src/transport_capture_fairness_native_tests.rs",
    "main_batch.rs": "src/main_batch.rs",
    "connection_readers.rs": "src/connection_readers.rs",
    "connection_readers_tests.rs": "src/connection_readers_tests.rs",
    "metadata_fairness_native_tests.rs": "src/metadata_fairness_native_tests.rs",
    "control_dynamic.rs": "src/control_dynamic.rs",
    "control_subscription.rs": "src/control_subscription.rs",
    "control_dynamic_native_tests.rs": "src/control_dynamic_native_tests.rs",
    "control_line.rs": "src/control_line.rs",
    "control_line_tests.rs": "src/control_line_tests.rs",
    "control_command.rs": "src/control_command.rs",
    "control_command_tests.rs": "src/control_command_tests.rs",
    "control_collect.rs": "src/control_collect.rs",
    "control_output.rs": "src/control_output.rs",
    "control_queue.rs": "src/control_queue.rs",
    "control_queue_tests.rs": "src/control_queue_tests.rs",
    "control_queue_native_tests.rs": "src/control_queue_native_tests.rs",
    "transport_overlay_rows.rs": "src/transport_overlay_rows.rs",
    "transport_overlay_native_tests.rs": "src/transport_overlay_native_tests.rs",
    "transport_encode_queue.rs": "src/transport_encode_queue.rs",
    "transport_encode_queue_tests.rs": "src/transport_encode_queue_tests.rs",
    "transport_encode_runtime.rs": "src/transport_encode_runtime.rs",
    "transport_encode_native_tests.rs": "src/transport_encode_native_tests.rs",
    "transport_encode_work.rs": "src/transport_encode_work.rs",
    "transport_io_observation.rs": "src/transport_io_observation.rs",
    "transport_worker_memory.rs": "src/transport_worker_memory.rs",
    "reply_cell.rs": "src/reply_cell.rs",
 "transport_resync_control_tests.rs": "src/transport_resync_control_tests.rs",
    "transport_line.rs": "src/transport_line.rs",
    "transport_copy_policy.rs": "src/transport_copy_policy.rs",
    "transport_view_notify.rs": "src/transport_view_notify.rs",
 "transport_copy_gesture.rs":"src/transport_copy_gesture.rs",
 "transport_copy_authority.rs":"src/transport_copy_authority.rs",
 "transport_copy_authority_native_tests.rs":"src/transport_copy_authority_native_tests.rs",
 "transport_copy_interaction.rs":"src/transport_copy_interaction.rs",
 "transport_copy_effect.rs":"src/transport_copy_effect.rs",
 "transport_copy_capture.rs":"src/transport_copy_capture.rs",
    "transport_mouse_gestures.rs": "src/transport_mouse_gestures.rs",
    "transport_input_outcome.rs": "src/transport_input_outcome.rs",
    "transport_input_outcome_tests.rs": "src/transport_input_outcome_tests.rs",
    "input_capacity.rs": "src/input_capacity.rs",
    "transport_wheel.rs": "src/transport_wheel.rs",
    "transport_mouse_rpc.rs": "src/transport_mouse_rpc.rs",
    "transport_mouse_schema.rs": "src/transport_mouse_schema.rs",
    "transport_mouse_encoding.rs": "src/transport_mouse_encoding.rs",
    "transport_mouse_encoding_tests.rs": "src/transport_mouse_encoding_tests.rs",
    "input_admission.rs": "src/input_admission.rs",
    "native_mouse_release.rs": "src/native_mouse_release.rs",
    "native_mouse.rs": "src/native_mouse.rs",
    "native_mouse_tests.rs": "src/native_mouse_tests.rs",
    "native_mouse_budget.rs": "src/native_mouse_budget.rs",
    "transport_copy_schema.rs": "src/transport_copy_schema.rs",
    "transport_copy.rs": "src/transport_copy.rs",
    "transport_copy_schema_tests.rs": "src/transport_copy_schema_tests.rs",
    "resize_observation.rs": "src/resize_observation.rs",
    "resize_observation_tests.rs": "src/resize_observation_tests.rs",
    "transport_viewport.rs": "src/transport_viewport.rs",
    "transport_input_prepare.rs": "src/transport_input_prepare.rs",
    "native_mode.rs": "src/native_mode.rs",
    "native_mode_tests.rs": "src/native_mode_tests.rs",
    "native_interrupt.rs": "src/native_interrupt.rs",
    "native_key.rs": "src/native_key.rs",
    "native_key_tests.rs": "src/native_key_tests.rs",
    "native_paste_budget.rs": "src/native_paste_budget.rs",
    "native_paste_budget_tests.rs": "src/native_paste_budget_tests.rs",
    "transport_input_tests.rs": "src/transport_input_tests.rs",
    "transport_ingress_tests.rs": "src/transport_ingress_tests.rs",    "transport_ingress.rs": "src/transport_ingress.rs",
    "transport_input.rs": "src/transport_input.rs",
    "transport_input_rpc.rs": "src/transport_input_rpc.rs",
    "transport_input_runtime.rs": "src/transport_input_runtime.rs",
    "event_payload.rs": "src/event_payload.rs",
    "event_slots.rs": "src/event_slots.rs",
    "event_future_tests.rs": "src/event_future_tests.rs",
    "event_source.rs": "src/event_source.rs",
    "event_future.rs": "src/event_future.rs",
    "event_rpc.rs": "src/event_rpc.rs",
    "event_send.rs": "src/event_send.rs",
    "transport_endpoint_watch.rs": "src/transport_endpoint_watch.rs",
    "transport_endpoint_control.rs": "src/transport_endpoint_control.rs",
    "transport_endpoint_state.rs": "src/transport_endpoint_state.rs",
    "transport_endpoint_runtime.rs": "src/transport_endpoint_runtime.rs",
    "transport_endpoint.rs": "src/transport_endpoint.rs",
    "transport_endpoint_io.rs": "src/transport_endpoint_io.rs",
    "transport_endpoint_rpc.rs": "src/transport_endpoint_rpc.rs",
    "transport_bind.rs": "src/transport_bind.rs",
    "transport_capability.rs": "src/transport_capability.rs",
    "wire_json.rs": "src/wire_json.rs",
    "wire_json_text.rs": "src/wire_json_text.rs",
    "wire_json_tests.rs": "src/wire_json_tests.rs",
    "wire_message.rs": "src/wire_message.rs",
    "wire_message_tests.rs": "src/wire_message_tests.rs",
    "input_observation.rs": "src/input_observation.rs",
    "input_observation_tests.rs": "src/input_observation_tests.rs",
    "input_origin.rs": "src/input_origin.rs",
    "input_origin_tests.rs": "src/input_origin_tests.rs",
    "input_operation.rs": "src/input_operation.rs",
    "input_request.rs": "src/input_request.rs",
    "native_payload.rs": "src/native_payload.rs",
    "native_payload_tests.rs": "src/native_payload_tests.rs",
    "transport_identity.rs": "src/transport_identity.rs",
    "transport_identity_tests.rs": "src/transport_identity_tests.rs",
    "transport_scope.rs": "src/transport_scope.rs",
    "transport_scope_tests.rs": "src/transport_scope_tests.rs",
    "transport_native_scope.rs": "src/transport_native_scope.rs",
    "delivery_ledger.rs": "src/delivery_ledger.rs",
    "delivery_ledger_tests.rs": "src/delivery_ledger_tests.rs",
    "view_slot.rs": "src/view_slot.rs",
    "view_slot_tests.rs": "src/view_slot_tests.rs",
    "frame_json.rs": "src/frame_json.rs",
    "frame_json_tests.rs": "src/frame_json_tests.rs",
    "frame_text.rs": "src/frame_text.rs",
    "frame_text_tests.rs": "src/frame_text_tests.rs",
    "snapshot.rs": "src/snapshot.rs",
    "snapshot_tests.rs": "src/snapshot_tests.rs",
    "snapshot_memory.rs": "src/snapshot_memory.rs",
    "snapshot_memory_tests.rs": "src/snapshot_memory_tests.rs",
    "capture_text.rs": "src/capture_text.rs",
    "capture_text_tests.rs": "src/capture_text_tests.rs",
    "transport_memory.rs": "src/transport_memory.rs",
    "transport_memory_unit.rs": "src/transport_memory_unit.rs",
    "reply_flow.rs": "src/reply_flow.rs",
    "reply_flow_tests.rs": "src/reply_flow_tests.rs",
    "reply_payload.rs": "src/reply_payload.rs",
    "reply_payload_tests.rs": "src/reply_payload_tests.rs",
    "reply_line.rs": "src/reply_line.rs",
    "reply_line_tests.rs": "src/reply_line_tests.rs",
    "view_work.rs": "src/view_work.rs",
    "view_work_tests.rs": "src/view_work_tests.rs",
    "view_revision_tests.rs": "crates/vt100-psmux/tests/asd_view_revision.rs",
    "wire_record.rs": "src/wire_record.rs",
    "wire_record_tests.rs": "src/wire_record_tests.rs",
    "transport_view.rs": "src/transport_view.rs",
    "transport_view_json.rs": "src/transport_view_json.rs",
    "transport_view_validate.rs": "src/transport_view_validate.rs",
    "transport_view_tests.rs": "src/transport_view_tests.rs",
    "transport_capture.rs": "src/transport_capture.rs",
    "transport_capture_meta.rs": "src/transport_capture_meta.rs",
    "transport_capture_probe.rs": "src/transport_capture_probe.rs",
}


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def check_added_whitespace(patch):
    for line in patch.read_text().splitlines():
        if line.startswith("+") and not line.startswith("+++"):
            if line[1:] != line[1:].rstrip():
                raise ValueError("Added source line has trailing whitespace")


def prepare(archive, destination):
    baseline = HERE.parent / "psmux-compact-view" / "prepare.py"
    spec = importlib.util.spec_from_file_location("asd_fixed_compact", baseline)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    root = module.prepare(archive, destination)
    compact = json.loads((destination / "source-manifest.json").read_text())
    patch = HERE / "candidate.patch"
    check_added_whitespace(patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(patch)], cwd=root,
                       check=True, capture_output=True)
    resource_patch = HERE / "resource.patch"
    check_added_whitespace(resource_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(resource_patch)], cwd=root, check=True, capture_output=True)
    control_patch = HERE / "control.patch"
    check_added_whitespace(control_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(control_patch)], cwd=root, check=True, capture_output=True)
    admission_patch = HERE / "control-admission.patch"
    check_added_whitespace(admission_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(admission_patch)], cwd=root, check=True, capture_output=True)
    main_operations_patch = HERE / "main-operations.patch"
    check_added_whitespace(main_operations_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(main_operations_patch)], cwd=root, check=True, capture_output=True)
    native_resize_patch = HERE / "native-resize.patch"
    check_added_whitespace(native_resize_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(native_resize_patch)], cwd=root, check=True, capture_output=True)
    format_budget_patch = HERE / "format-budget.patch"
    check_added_whitespace(format_budget_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(format_budget_patch)], cwd=root, check=True, capture_output=True)
    legacy_admission_patch = HERE / "legacy-admission.patch"
    check_added_whitespace(legacy_admission_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(legacy_admission_patch)], cwd=root, check=True, capture_output=True)
    format_operators_patch = HERE / "format-operators.patch"
    check_added_whitespace(format_operators_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(format_operators_patch)], cwd=root, check=True, capture_output=True)
    format_context_patch = HERE / "format-context.patch"
    check_added_whitespace(format_context_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(format_context_patch)], cwd=root, check=True, capture_output=True)
    before_lock = (root / "Cargo.lock").read_text()
    format_tasks_patch = HERE / "format-tasks.patch"
    check_added_whitespace(format_tasks_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(format_tasks_patch)], cwd=root, check=True, capture_output=True)
    begin = before_lock.index('name = "psmux"\n')
    end = before_lock.index("\n[[package]]", begin)
    section = before_lock[begin:end]
    if section.count(' "glob",\n') != 1 or 'name = "libc"\nversion = "0.2.190"' not in before_lock:
        raise ValueError("Fixed existing libc dependency seam differs")
    expected = before_lock[:begin] + section.replace(' "glob",\n', ' "glob",\n "libc",\n') + before_lock[end:]
    if (root / "Cargo.lock").read_text() != expected:
        raise ValueError("Only the existing locked libc root edge may change")
    checked_patch = HERE / "format-expansion.patch"
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(checked_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    legacy_format_patch = HERE / "legacy-format-owner.patch"
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(legacy_format_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    listing_patch = HERE / "listing-response.patch"
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(listing_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    legacy_checked_patch = HERE / "legacy-checked-owner.patch"
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(legacy_checked_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    sync_hold_patch = HERE / "sync-hold.patch"
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(sync_hold_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    observation_patch = HERE / "format-observation.patch"
    check_added_whitespace(observation_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(observation_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    native_format_patch = HERE / "format-native.patch"
    check_added_whitespace(native_format_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(native_format_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    subscription_patch = HERE / "control-subscription.patch"
    check_added_whitespace(subscription_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(subscription_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    metadata_patch = HERE / "metadata-observation.patch"
    check_added_whitespace(metadata_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(metadata_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    default_listing_patch = HERE / "default-listing.patch"
    check_added_whitespace(default_listing_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(default_listing_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    background_cache_patch = HERE / "background-cache.patch"
    check_added_whitespace(background_cache_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(background_cache_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    render_budget_patch = HERE / "render-budget.patch"
    check_added_whitespace(render_budget_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(render_budget_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    render_native_patch = HERE / "render-native.patch"
    check_added_whitespace(render_native_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(render_native_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    preview_budget_patch = HERE / "preview-budget.patch"
    check_added_whitespace(preview_budget_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(preview_budget_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    render_search_patch = HERE / "render-search.patch"
    check_added_whitespace(render_search_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(render_search_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    typed_layout_patch = HERE / "typed-layout.patch"
    check_added_whitespace(typed_layout_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(typed_layout_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    legacy_layout_patch = HERE / "legacy-layout.patch"
    check_added_whitespace(legacy_layout_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(legacy_layout_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    fast_view_patch = HERE / "fast-view.patch"
    check_added_whitespace(fast_view_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(fast_view_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    tree_metadata_patch = HERE / "metadata.patch"
    check_added_whitespace(tree_metadata_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(tree_metadata_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    popup_storage_patch = HERE / "popup-storage.patch"
    check_added_whitespace(popup_storage_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(popup_storage_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    run_shell_jobs_patch = HERE / "run-shell-jobs.patch"
    check_added_whitespace(run_shell_jobs_patch)
    subprocess.run(["patch", "-p1", "--batch", "--forward", "-i", str(run_shell_jobs_patch)], cwd=root, check=True, stdout=subprocess.DEVNULL)
    program_patch = HERE.parent / "psmux-program-observation" / "parser.patch"
    check_added_whitespace(program_patch)
    for extra in [["--check"], []]:
        subprocess.run(["git", "apply", *extra, str(program_patch)], cwd=root, check=True, capture_output=True)
    for source, target in MODULES.items():
        original = HERE / source
        if len(original.read_text().splitlines()) > 500:
            raise ValueError("Independent module exceeds 500 physical lines")
        path = root / target
        path.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(original, path)
    files = {p.relative_to(root).as_posix(): sha(p)
             for p in sorted(root.rglob("*")) if p.is_file()}
    manifest = {
        "phase": "ADR-0097-A1/A2 and B stateful view/control service candidate; production entry/base/input/events/full health not enabled",
        "format_context_dispatch": "CONTROL/legacy read-only/checked and subscriptions; bounded internal status/tab and native command/path observations; other internal queries remain",
        "base_source_sha256": module.BASE_SHA256,
        "compact_patch_sha256": compact["patch_sha256"],
        "patch_sha256": sha(patch),
        "resource_patch_sha256": sha(resource_patch),
        "control_patch_sha256": sha(control_patch),
        "control_admission_patch_sha256": sha(admission_patch),
        "native_resize_patch_sha256": sha(native_resize_patch),
        "main_operations_patch_sha256": sha(main_operations_patch),
        "format_budget_patch_sha256": sha(format_budget_patch),
        "legacy_admission_patch_sha256": sha(legacy_admission_patch),
        "format_operators_patch_sha256": sha(format_operators_patch),
        "format_context_patch_sha256": sha(format_context_patch),
        "format_tasks_patch_sha256": sha(format_tasks_patch),
        "format_expansion_patch_sha256": sha(checked_patch),
        "legacy_format_owner_patch_sha256": sha(legacy_format_patch),
        "listing_response_patch_sha256": sha(listing_patch),
        "legacy_checked_owner_patch_sha256": sha(legacy_checked_patch),
        "sync_hold_patch_sha256": sha(sync_hold_patch),
        "format_observation_patch_sha256": sha(observation_patch),
        "format_native_patch_sha256": sha(native_format_patch),
        "control_subscription_patch_sha256": sha(subscription_patch),
        "metadata_observation_patch_sha256": sha(metadata_patch),
        "default_listing_patch_sha256": sha(default_listing_patch),
        "background_cache_patch_sha256": sha(background_cache_patch),
        "render_budget_patch_sha256": sha(render_budget_patch),
        "render_native_patch_sha256": sha(render_native_patch),
        "preview_budget_patch_sha256": sha(preview_budget_patch),
        "render_search_patch_sha256": sha(render_search_patch),
        "typed_layout_patch_sha256": sha(typed_layout_patch),
        "legacy_layout_patch_sha256": sha(legacy_layout_patch),
        "fast_view_patch_sha256": sha(fast_view_patch),
        "tree_metadata_patch_sha256": sha(tree_metadata_patch),
        "popup_storage_patch_sha256": sha(popup_storage_patch),
        "run_shell_jobs_patch_sha256": sha(run_shell_jobs_patch),
        "dependency_versions_and_checksums_unchanged": True,
        "root_dependency_added": "existing libc =0.2.190 on non-Windows only",
        "modules": {name: sha(HERE / name) for name in MODULES},
        "dependency_lock_unchanged": files["Cargo.lock"] == compact["source_files"]["Cargo.lock"],
        "windows_features_added": ["Win32_Security_Cryptography",
                                   "Win32_System_JobObjects", "Win32_System_Threading",
                                   "Win32_System_Diagnostics_ToolHelp", "Win32_System_Pipes"],
        "source_files": files,
        "native_windows_executed": False,
    }
    (destination / "source-manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    return root


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    args = parser.parse_args()
    try:
        root = prepare(args.archive, args.destination)
    except (OSError, ValueError, subprocess.CalledProcessError):
        parser.exit(1, "Transport candidate preparation failed; isolated evidence retained\n")
    print(root)


if __name__ == "__main__":
    main()
