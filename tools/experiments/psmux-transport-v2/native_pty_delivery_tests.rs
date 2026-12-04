use crate::delivery_ledger::Outcome;
use crate::pane::{spawn_pane_write_queue_with, PasteInjectResult};
use portable_pty::{native_pty_system, Child, CommandBuilder, PtySize};
use std::io::{Read, Write};
use std::path::PathBuf;
use std::sync::{mpsc, Arc};
use std::time::{Duration, Instant, SystemTime, UNIX_EPOCH};

struct OwnedDir(PathBuf);
impl Drop for OwnedDir {
    fn drop(&mut self) {
        let _ = std::fs::remove_dir_all(&self.0);
    }
}
struct OwnedChild(Box<dyn Child + Send + Sync>);
impl Drop for OwnedChild {
    fn drop(&mut self) {
        if matches!(self.0.try_wait(), Ok(None)) {
            let _ = self.0.kill();
        }
        // Failure cleanup must also be bounded. A broken fixture cannot
        // indefinitely hold cargo in a blocking wait on an exiting PTY child.
        for _ in 0..200 {
            if !matches!(self.0.try_wait(), Ok(None)) {
                return;
            }
            std::thread::sleep(Duration::from_millis(5));
        }
        eprintln!("owned PTY cleanup incomplete; original child identity requires audit");
    }
}

#[test]
fn actual_pinned_pty_queue_receipts_keep_original_shell_identity_and_draft_state() {
    let nonce = SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .unwrap()
        .as_nanos();
    let root = OwnedDir(
        std::env::temp_dir().join(format!("asd-delivery-pty-{}-{nonce}", std::process::id())),
    );
    std::fs::create_dir(&root.0).unwrap();
    let pair = native_pty_system()
        .openpty(PtySize {
            rows: 32,
            cols: 120,
            pixel_width: 0,
            pixel_height: 0,
        })
        .unwrap();
    let mut command = CommandBuilder::new("/bin/sh");
    command.arg("-i");
    command.env_clear();
    command.cwd(&root.0);
    for (key, value) in [
        ("HOME", root.0.to_str().unwrap()),
        ("PATH", "/usr/bin:/bin"),
        ("TERM", "xterm-256color"),
        ("LANG", "C"),
    ] {
        command.env(key, value);
    }
    let mut child = OwnedChild(pair.slave.spawn_command(command).unwrap());
    assert!(child.0.process_id().is_some_and(|pid| pid > 0));
    drop(pair.slave);
    let mut reader = pair.master.try_clone_reader().unwrap();
    let (done, received) = mpsc::sync_channel(1);
    let reading = std::thread::spawn(move || {
        let mut tail = Vec::new();
        let mut total = 0usize;
        let mut before = false;
        let mut after = false;
        let mut reported = false;
        let mut chunk = [0u8; 1024];
        while let Ok(n) = reader.read(&mut chunk) {
            if n == 0 {
                break;
            }
            total += n;
            if total > 64 * 1024 {
                break;
            }
            tail.extend_from_slice(&chunk[..n]);
            before |= tail
                .windows(b"DELIVERY_BEFORE_kept".len())
                .any(|s| s == b"DELIVERY_BEFORE_kept");
            after |= tail
                .windows(b"DELIVERY_AFTER_kept".len())
                .any(|s| s == b"DELIVERY_AFTER_kept");
            if before && after {
                if !reported {
                    let _ = done.send((before, after, total));
                    reported = true;
                }
            }
            if tail.len() > 4096 {
                tail.drain(..tail.len() - 4096);
            }
        }
        if !reported {
            let _ = done.send((before, after, total));
        }
    });
    let raw = pair.master.take_writer().unwrap();
    let mut writer = spawn_pane_write_queue_with(
        raw,
        Arc::new(|_, _, _| PasteInjectResult {
            consumed: 0,
            complete: false,
        }),
    );
    for text in [
        "ASD_D_TOKEN=kept; ASD_D_PID=$$; printf '\\033[HDELIVERY_BEFORE_%s\\n' \"$ASD_D_TOKEN\"\r",
        "test \"$$\" = \"$ASD_D_PID\" && printf '\\033[HDELIVERY_AFTER_%s\\n' \"$ASD_D_TOKEN\"\r",
    ] {
        let start = writer.begin_delivery().unwrap();
        writer.write_all(text.as_bytes()).unwrap();
        assert_eq!(
            writer
                .finish_delivery(start)
                .unwrap()
                .wait_timeout(Duration::from_secs(3)),
            Some(Outcome::Written { queued_items: 1 })
        );
    }
    let (before, after, bytes) = received
        .recv_timeout(Duration::from_secs(5))
        .expect("owned shell response missing; raw data omitted");
    assert!(
        before && after,
        "original shell PID/non-export variable continuity failed"
    );
    assert!(bytes <= 64 * 1024);
    assert!(child.0.try_wait().unwrap().is_none());
    let start = writer.begin_delivery().unwrap();
    writer.write_all(b"exit\r").unwrap();
    assert_eq!(
        writer
            .finish_delivery(start)
            .unwrap()
            .wait_timeout(Duration::from_secs(3)),
        Some(Outcome::Written { queued_items: 1 })
    );
    let end = Instant::now() + Duration::from_secs(3);
    loop {
        if let Some(status) = child.0.try_wait().unwrap() {
            assert!(status.success());
            break;
        }
        assert!(Instant::now() < end, "owned shell did not exit normally");
        std::thread::sleep(Duration::from_millis(5));
    }
    drop(writer);
    drop(pair.master);
    reading.join().unwrap();
    eprintln!("owned pinned Unix PTY: same positive shell PID and non-export variable, three native receipts, normal exit, observed_bytes={bytes}, raw_retained=false");
}
