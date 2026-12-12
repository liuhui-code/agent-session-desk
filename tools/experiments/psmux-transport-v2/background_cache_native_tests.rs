// ASD original MIT. Exercise the original internal AsyncFormatGuard/evaluator.
#[test]
fn asd_background_cache_contention_never_blocks_main_or_executes_a_helper() {
    use std::sync::{Arc, Barrier};
    use std::time::{Duration, Instant};
    let f = AsdEncodingFixture::new();
    let ready = Arc::new(Barrier::new(2));
    let cache = &f.app.format_shell_cache;
    let elapsed = std::thread::scope(|scope| {
        let entered = ready.clone();
        let held = scope.spawn(move || {
            let _cache = cache.lock().unwrap();
            entered.wait();
            std::thread::sleep(Duration::from_millis(500));
        });
        ready.wait();
        let _async = crate::format::AsyncFormatGuard::new();
        let start = Instant::now();
        let text = crate::format::expand_format("#(printf PUBLIC_UNUSED)", &f.app);
        let elapsed = start.elapsed();
        assert!(text.is_empty());
        held.join().unwrap();
        elapsed
    });
    eprintln!("public_cache_hold_ms=500 main_read_us={}", elapsed.as_micros());
    assert!(elapsed < Duration::from_millis(30), "internal status blocked on a cache mutex");
}
#[test]
fn asd_background_cache_cannot_retain_unbounded_command_keys() {
    let mut f = AsdEncodingFixture::new();
    let (tx, rx) = std::sync::mpsc::sync_channel(2);
    f.app.format_job_tx = Some(tx);
    let _async = crate::format::AsyncFormatGuard::new();
    for index in 0..3 {
        let command = format!("echo PUBLIC_{} #{}", index, "x".repeat(60000));
        let text = crate::format::expand_format(&format!("#({})", command), &f.app);
        assert!(text.is_empty());
    }
    let bytes: usize = f.app.format_shell_cache.lock().unwrap().iter()
        .map(|(key,value)| key.capacity() + value.value.capacity()).sum();
    // Retire all short public helpers even on the expected RED.
    for _ in 0..3 { let _ = rx.recv_timeout(std::time::Duration::from_secs(2)); }
    eprintln!("public_commands=3 command_bytes=60000 retained_cache_bytes={}", bytes);
    assert!(bytes <= 128 * 1024, "internal cache retained unbounded command keys");
}
#[test]
fn asd_background_expired_keys_yield_capacity_to_a_new_status_command() {
    use std::time::{Duration, Instant};
    let mut f = AsdEncodingFixture::new();
    f.app.status_interval = 1;
    for index in 0..64 {
        assert!(crate::format_background::remember(&f.app, &format!("PUBLIC_OLD_{}", index), "OLD"));
    }
    for entry in f.app.format_shell_cache.lock().unwrap().values_mut() {
        entry.at = Instant::now() - Duration::from_secs(2);
    }
    let (send, receive) = std::sync::mpsc::sync_channel(2);
    f.app.format_job_tx = Some(send); f.app.format_job_rx = Some(receive);
    let _async = crate::format::AsyncFormatGuard::new();
    assert!(crate::format::expand_format("#(printf PUBLIC_EVICTED)", &f.app).is_empty());
    let until = Instant::now() + Duration::from_secs(1);
    while crate::format_background::drain(&f.app).0 == 0 {
        assert!(Instant::now() < until, "expired keys permanently refused a new command");
        std::thread::sleep(Duration::from_millis(2));
    }
    let cache = f.app.format_shell_cache.lock().unwrap();
    assert_eq!(cache.get("printf PUBLIC_EVICTED").unwrap().value, "PUBLIC_EVICTED");
    assert!(cache.len() <= 64);
}
#[test]
fn asd_background_disabled_cache_does_not_allocate_outside_the_pool() {
    use std::sync::atomic::Ordering;
    let used = crate::transport_memory::global().used.load(Ordering::Acquire);
    let pressure = crate::transport_memory::global().take(crate::transport_memory::LIMIT - used).unwrap();
    let (owner, largest) = crate::wire_json::allocation_probe::measure(crate::format_background::Owner::new);
    drop(owner); drop(pressure);
    assert_eq!(largest, 0, "a disabled cache allocated an unpaid owner");
}

fn asd_cached_fixture() -> AsdEncodingFixture {
    let mut f = AsdEncodingFixture::new();
    let (send, receive) = std::sync::mpsc::sync_channel(2);
    f.app.format_job_tx = Some(send); f.app.format_job_rx = Some(receive);
    f
}
fn asd_cached_start(app: &crate::types::AppState, command: &str) {
    let _async = crate::format::AsyncFormatGuard::new();
    let _ = crate::format::expand_format(&format!("#({})", command), app);
}
fn asd_cached_reply(app: &crate::types::AppState) -> crate::format_background::Reply {
    app.format_job_rx.as_ref().unwrap().recv_timeout(std::time::Duration::from_secs(2)).expect("real helper reply")
}
#[test]
fn asd_background_late_reply_cannot_overwrite_a_new_one_shot_value() {
    let f = asd_cached_fixture();
    let key = "printf PUBLIC_OLD";
    asd_cached_start(&f.app, key);
    let reply = asd_cached_reply(&f.app);
    assert!(crate::format_background::remember(&f.app, key, "PUBLIC_NEW"));
    let at = f.app.format_shell_cache.lock().unwrap().get(key).unwrap().at;
    f.app.format_job_tx.as_ref().unwrap().try_send(reply).unwrap_or_else(|_| panic!("owned reply return"));
    assert_eq!(crate::format_background::drain(&f.app).0, 1);
    let cache = f.app.format_shell_cache.lock().unwrap();
    assert_eq!(cache[key].value, "PUBLIC_NEW"); assert_eq!(cache[key].at, at);
    assert!(!cache[key].running);
}
#[test]
fn asd_background_original_run_is_rechecked_and_same_command_can_recover() {
    let mut f = asd_cached_fixture();
    let key = "printf PUBLIC_CURRENT";
    asd_cached_start(&f.app, key);
    let reply = asd_cached_reply(&f.app);
    let pane = crate::tree::active_pane_mut(&mut f.app.windows[0].root, &vec![]).unwrap();
    pane.data_version = std::sync::Arc::new(std::sync::atomic::AtomicU64::new(0));
    crate::format_background::poll(&f.app);
    f.app.format_job_tx.as_ref().unwrap().try_send(reply).unwrap_or_else(|_| panic!("owned reply return"));
    assert_eq!(crate::format_background::drain(&f.app).0, 1);
    assert!(f.app.format_shell_cache.lock().unwrap()[key].value.is_empty());
    asd_cached_start(&f.app, key);
    let reply = asd_cached_reply(&f.app);
    f.app.format_job_tx.as_ref().unwrap().try_send(reply).unwrap_or_else(|_| panic!("owned reply return"));
    assert_eq!(crate::format_background::drain(&f.app).0, 1);
    assert_eq!(f.app.format_shell_cache.lock().unwrap()[key].value, "PUBLIC_CURRENT");
}
#[test]
fn asd_background_undrained_replies_keep_quota_but_leave_two_foreground_slots() {
    use crate::types::CtrlReq;
    use std::sync::mpsc;
    use std::time::{Duration, Instant};
    let mut f = asd_cached_fixture();
    asd_cached_start(&f.app, "printf PUBLIC_ONE");
    asd_cached_start(&f.app, "printf PUBLIC_TWO");
    let one = asd_cached_reply(&f.app); let two = asd_cached_reply(&f.app);
    assert!(crate::format_task::background_slot().is_none(), "reply refunded background capacity before consumption");
    asd_cached_start(&f.app, "printf PUBLIC_REFUSED");
    assert!(!f.app.format_shell_cache.lock().unwrap().contains_key("printf PUBLIC_REFUSED"));
    let (main, receive) = mpsc::channel(); f.app.control_tx = Some(main.clone());
    let (client, _notifications) = crate::control_queue::channel(None).unwrap();
    let mut holds = Vec::new(); let mut replies = Vec::new();
    for text in ["PUBLIC_FRONT_ONE", "PUBLIC_FRONT_TWO"] {
        let source = crate::control_command::Scope::enter(&client, 32).unwrap();
        let (send, response) = mpsc::channel();
        crate::control_command::send(&main, CtrlReq::ExpandChecked { response: send, format: text.into(), untimed: false, client: None }).unwrap();
        let (request, guard) = loop {
            match receive.recv().unwrap() {
                CtrlReq::FormatQuery(query) => { query.serve(&mut f.app); }
                CtrlReq::FormatComplete(done) => { done.finish(&mut f.app); }
                request => break crate::control_command::unpack(request).unwrap(),
            }
        };
        holds.push(source.hold()); drop(source);
        crate::format_task::submit(request, &f.app, guard.unwrap()); replies.push((response, text));
    }
    let until = Instant::now() + Duration::from_millis(250);
    for (reply, text) in replies {
        loop {
            match reply.try_recv() {
                Ok(value) => { assert_eq!(value.unwrap(), text); break; }
                Err(mpsc::TryRecvError::Disconnected) => panic!("foreground response lost"),
                Err(mpsc::TryRecvError::Empty) => {}
            }
            assert!(Instant::now() < until, "undrained background replies starved foreground");
            asd_dynamic_step(&mut f.app, &receive);
        }
    }
    drop(holds); drop((one, two));
    assert!(crate::format_task::background_slot().is_some());
}
#[test]
#[cfg(unix)]
fn asd_background_helper_limit_and_deadline_never_publish_partial_stdout() {
    use std::time::{Duration, Instant};
    for (command, reason) in [
        ("printf PUBLIC_PARTIAL; yes x | head -c 70000", "shell-output-limit"),
        ("printf PUBLIC_PARTIAL; sleep 4; printf PUBLIC_TOO_LATE", "job-timeout"),
    ] {
        let f = asd_cached_fixture();
        assert!(crate::format_background::remember(&f.app, command, "PUBLIC_LAST"));
        f.app.format_shell_cache.lock().unwrap().get_mut(command).unwrap().at = Instant::now() - Duration::from_secs(30);
        asd_cached_start(&f.app, command);
        let reply = f.app.format_job_rx.as_ref().unwrap().recv_timeout(Duration::from_secs(5)).expect("bounded original helper return");
        assert_eq!(reply.failure_reason(), Some(reason));
        f.app.format_job_tx.as_ref().unwrap().try_send(reply).unwrap_or_else(|_| panic!("owned reply return"));
        assert_eq!(crate::format_background::drain(&f.app).0, 1);
        let cache = f.app.format_shell_cache.lock().unwrap();
        assert_eq!(cache[command].value, "PUBLIC_LAST"); assert!(!cache[command].running);
    }
}
