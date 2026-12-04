#!/usr/bin/env python3
"""Register the real partial service only in an isolated, fingerprinted test build."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--destination", type=Path, required=True)
    parser.add_argument("--capture-delay-ms", type=int, default=0)
    parser.add_argument("--control-delay-ms", type=int, default=0)
    parser.add_argument("--publish-delay-ms", type=int, default=0)
    parser.add_argument("--finish-delay-ms", type=int, default=0)
    parser.add_argument("--watch-poll-delay-ms", type=int, default=0)
    parser.add_argument("--mode-query-delay-ms", type=int)
    parser.add_argument("--mode-handoff-delay-ms", type=int, default=0)
    parser.add_argument("--view-return-delay-ms", type=int, default=0)
    parser.add_argument("--native-write-delay-ms", type=int, default=0)
    parser.add_argument("--copy-prefix-bypass", action="store_true")
    args = parser.parse_args()
    if not 0 <= args.capture_delay_ms <= 5000:
        parser.error("bounded capture delay required")
    if not 0 <= args.control_delay_ms <= 100:
        parser.error("bounded control delay required")
    if not 0 <= args.publish_delay_ms <= 4000:
        parser.error("bounded result handoff delay required")
    if not 0 <= args.finish_delay_ms <= 1000 or not 0 <= args.watch_poll_delay_ms <= 1000:
        parser.error("bounded failure handoff delay required")
    if args.mode_query_delay_ms is not None and not 0 <= args.mode_query_delay_ms <= 4000:
        parser.error("bounded mode query delay required")
    if not 0 <= args.mode_handoff_delay_ms <= 200 or not 0 <= args.view_return_delay_ms <= 4000:
        parser.error("bounded handoff/view return delay required")
    if args.mode_handoff_delay_ms and args.mode_query_delay_ms is None:
        parser.error("mode preparation fixture required for handoff delay")
    if not 0 <= args.native_write_delay_ms <= 4000:
        parser.error("bounded original native write delay required")
    source, destination = args.source.resolve(), args.destination.resolve()
    manifest = source.parent / "source-manifest.json"
    record = json.loads(manifest.read_text())
    if destination.exists() or destination.is_symlink():
        raise ValueError("fresh isolated destination required")
    for name, digest in record["source_files"].items():
        path = source / name
        if path.is_symlink() or sha(path) != digest:
            raise ValueError("prepared source fingerprint differs")
    root = destination / "psmux-alpha.1"
    shutil.copytree(source, root)
    path = root / "src/server/connection.rs"
    text = path.read_text()
    marker = 'let is_subscription = matches!(line.trim(),'
    if text.count(marker) != 1:
        raise ValueError("fixed authenticated entry seam differs")
    injection = '''// TEST REGISTRATION ONLY. Original AUTH has already succeeded.
if line.trim() == crate::transport_capability::START.trim() {
    crate::transport_endpoint::serve(r, tx, client_id);
    return;
}
'''
    path.write_text(text.replace(marker, injection + marker, 1))
    if args.capture_delay_ms:
        rpc = root / "src/transport_endpoint_rpc.rs"
        text = rpc.read_text()
        marker = "pub fn handle(app: &mut AppState, r: Request) -> bool {"
        if text.count(marker) != 1:
            raise ValueError("fixed capture seam differs")
        injection = ("\n// TEST ONLY: stall actual Main, never replace capture or socket service.\n"
                     "if !r.first { std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.capture_delay_ms) + ")); }\n")
        rpc.write_text(text.replace(marker, marker + injection, 1))
    if args.control_delay_ms:
        io_source = root / "src/transport_endpoint_io.rs"
        text = io_source.read_text()
        marker = "        if result.is_err() {"
        if text.count(marker) != 1:
            raise ValueError("fixed output seam differs")
        injection = ("        // TEST ONLY: delay the original control writer after a full record.\n"
                     "        if kind == Kind::Control && result.is_ok() { std::thread::sleep("
                     "Duration::from_millis(" + str(args.control_delay_ms) + ")); }\n")
        io_source.write_text(text.replace(marker, injection + marker, 1))
    if args.publish_delay_ms:
        rpc = root / "src/transport_endpoint_rpc.rs"
        text = rpc.read_text()
        marker = "let _ = r.info.value.set(Ok(info));"
        if text.count(marker) != 1:
            raise ValueError("fixed metadata/result handoff seam differs")
        injection = ("\n// TEST ONLY: Cell alone must not retire the capture timer.\n"
                     "if !r.first { std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.publish_delay_ms) + ")); }\n")
        rpc.write_text(text.replace(marker, marker + injection, 1))
    if args.finish_delay_ms:
        runtime = root / "src/transport_endpoint_runtime.rs"
        text = runtime.read_text()
        marker = "shared.finish(result.err());"
        if text.count(marker) != 2:
            raise ValueError("fixed original reader/writer completion seams differ")
        injection = ("// TEST ONLY: pause before outer completion, not the native result.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.finish_delay_ms) + "));\n")
        runtime.write_text(text.replace(marker, injection + marker))
    if args.watch_poll_delay_ms:
        watcher = root / "src/transport_endpoint_watch.rs"
        text = watcher.read_text()
        marker = "let generation = shared.wake.generation();"
        if text.count(marker) != 1:
            raise ValueError("fixed supervisor scheduling seam differs")
        injection = ("\n// TEST ONLY: let original writer observe the real result first.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.watch_poll_delay_ms) + "));\n")
        watcher.write_text(text.replace(marker, marker + injection, 1))
    if args.mode_query_delay_ms is not None:
        planner = root / "src/transport_input_prepare.rs"
        text = planner.read_text()
        if text.count("cfg!(windows)") != 1:
            raise ValueError("fixed mode preparation gate differs")
        planner.write_text(text.replace("cfg!(windows)", "true", 1))
        pane = root / "src/pane.rs"
        text = pane.read_text()
        marker = "fn console_mode_query(pid:u32)->Option<u32> {"
        if text.count(marker) != 1:
            raise ValueError("fixed original mode query seam differs")
        injection = ("\n// TEST ONLY: original worker waits; actual API is unchanged.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.mode_query_delay_ms) + "));\n")
        pane.write_text(text.replace(marker, marker + injection, 1))
    if args.mode_handoff_delay_ms:
        path = root / "src/transport_input_rpc.rs"
        text = path.read_text()
        marker = "Ok(StartPhase::Query(ticket)) => {"
        if text.count(marker) != 1:
            raise ValueError("fixed preparing handoff seam differs")
        injection = ("\n// TEST ONLY: native query is ready before Main transfers the Box.\n"
                     "std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.mode_handoff_delay_ms) + "));\n")
        path.write_text(text.replace(marker, marker + injection, 1))
    if args.view_return_delay_ms:
        path = root / "src/transport_endpoint_runtime.rs"
        text = path.read_text()
        marker = "        self.offset = end;"
        if text.count(marker) != 1:
            raise ValueError("fixed original view record return seam differs")
        injection = ("        // TEST ONLY: last complete view bytes are visible; original call has not returned.\n"
                     "        if end == self.view.len() {std::thread::sleep(Duration::from_millis("
                     + str(args.view_return_delay_ms) + "));}\n")
        path.write_text(text.replace(marker, injection + marker, 1))
    if args.native_write_delay_ms:
        path = root / "src/pane.rs"
        text = path.read_text()
        marker = "                        if let Err(error) = inner.write_all(&buf) {"
        if text.count(marker) != 1:
            raise ValueError("fixed original native byte write seam differs")
        injection = ("                        // TEST ONLY: public one-byte fixture; original write still runs.\n"
                     "                        if buf.as_slice() == b\"Z\" {\n"
                     "                            if let Some(path) = std::env::var_os(\"ASD_TEST_NATIVE_WRITE_ENTERED\") { let _ = std::fs::write(path, b\"\"); }\n"
                     "                            std::thread::sleep(std::time::Duration::from_millis("
                     + str(args.native_write_delay_ms) + "));\n                        }\n")
        path.write_text(text.replace(marker, injection + marker, 1))
        text = path.read_text()
        marker = '                        crate::pty_trace::mark("w", 0, &buf);'
        if text.count(marker) != 1:
            raise ValueError("fixed original native flush completion seam differs")
        injection = ("                        if buf.as_slice() == b\"Z\" {\n"
                     "                            if let Some(path) = std::env::var_os(\"ASD_TEST_NATIVE_WRITE_ENTERED\") { let _ = std::fs::write(std::path::PathBuf::from(path).with_extension(\"done\"), b\"\"); }\n"
                     "                        }\n")
        path.write_text(text.replace(marker, injection + marker, 1))
    if args.copy_prefix_bypass:
        path = root / "src/transport_input_runtime.rs"
        text = path.read_text()
        marker = "        if first.mutation\n"
        if text.count(marker) != 1:
            raise ValueError("fixed mutation prefix seam differs")
        injection = "            && !first.dispatch.as_ref().is_some_and(|r| r.changes_copy())\n"
        path.write_text(text.replace(marker, marker + injection, 1))
    files = {p.relative_to(root).as_posix(): sha(p)
             for p in sorted(root.rglob("*")) if p.is_file()}
    result = {"fixture_only": True, "base_manifest_sha256": sha(manifest),
              "source_files": files, "original_authentication_retained": True,
              "capability_advertised": False, "product_entry_registered": False,
              "service_implementation_replaced": False,
              "capture_delay_ms": args.capture_delay_ms,
              "control_delay_ms": args.control_delay_ms}
    result["publish_delay_ms"] = args.publish_delay_ms
    result["finish_delay_ms"] = args.finish_delay_ms
    result["watch_poll_delay_ms"] = args.watch_poll_delay_ms
    result["mode_query_delay_ms"] = args.mode_query_delay_ms
    result["mode_handoff_delay_ms"] = args.mode_handoff_delay_ms
    result["view_return_delay_ms"] = args.view_return_delay_ms
    result["native_write_delay_ms"] = args.native_write_delay_ms
    result["copy_prefix_bypass"] = args.copy_prefix_bypass
    (destination / "source-manifest.json").write_text(json.dumps(result, indent=2) + "\n")
    print(root)


if __name__ == "__main__":
    main()
