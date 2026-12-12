// ASD original MIT. Retained native text, public fixture, no host popup/window.
#[test]
fn asd_popup_storage_transferred_text_keeps_its_capacity_until_mode_retires() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new();
    let text = "p".repeat(131072); let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    let value = crate::transport_memory::copy(&text).unwrap();
    assert!(crate::legacy_layout::native(&mut f.app, value));
    let retained = pool.used.load(Ordering::Acquire) - before;
    eprintln!("native_popup_public_text_bytes=131072 retained_quote_bytes={}", retained);
    assert!(retained >= text.capacity(), "native popup refunded a still-live transported String");
    let mode = std::mem::replace(&mut f.app.mode, crate::types::Mode::Passthrough);
    assert!(pool.used.load(Ordering::Acquire) >= before + text.capacity(), "moving Mode detached its owner");
    drop(mode); assert_eq!(pool.used.load(Ordering::Acquire), before);
}
#[test]
fn asd_popup_storage_plain_text_refuses_before_replacing_mode_when_pool_is_full() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let text = "p".repeat(131072);
    let pool = crate::transport_memory::global(); let used = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - used - 16384).unwrap();
    crate::legacy_layout::popup(&mut f.app, "public".into(), text);
    assert!(matches!(f.app.mode, crate::types::Mode::Passthrough), "native text bypassed the common pool");
    drop(pressure);
}
#[test]
fn asd_popup_storage_replacement_refusal_preserves_original_text_and_quotes() {
    use std::sync::atomic::Ordering;
    let mut f = AsdEncodingFixture::new(); let pool = crate::transport_memory::global();
    let before = pool.used.load(Ordering::Acquire);
    crate::legacy_layout::popup(&mut f.app, "first".into(), "a".repeat(131072));
    let held = pool.used.load(Ordering::Acquire);
    let pressure = pool.take(crate::transport_memory::LIMIT - held - 16384).unwrap();
    crate::legacy_layout::popup(&mut f.app, "second".into(), "b".repeat(131072));
    match &f.app.mode {
        crate::types::Mode::PopupMode { command, output, .. } => { assert_eq!(command,"first"); assert_eq!(output.len(),131072); assert!(output.bytes().all(|c|c==b'a')); }
        _ => panic!("the original popup was lost"),
    }
    drop(pressure); assert_eq!(pool.used.load(Ordering::Acquire),held);
    crate::legacy_layout::popup(&mut f.app,"second".into(),"next".into());
    f.app.mode=crate::types::Mode::Passthrough;
    assert_eq!(pool.used.load(Ordering::Acquire),before);
}
#[test]
fn asd_popup_storage_failed_title_admission_retires_text_before_its_old_quotes() {
    use std::sync::atomic::Ordering;
    let mut f=AsdEncodingFixture::new(); let pool=crate::transport_memory::global();
    let base=pool.used.load(Ordering::Acquire); let text="p".repeat(131072);
    let value=crate::transport_memory::copy(&text).unwrap(); let title="t".repeat(131072);
    let used=pool.used.load(Ordering::Acquire);
    let pressure=pool.take(crate::transport_memory::LIMIT-used-16384).unwrap();
    assert!(!crate::native_popup::shared(&mut f.app,title,value,u16::MAX));
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough));
    assert_eq!(pool.used.load(Ordering::Acquire),base+pressure.bytes()); drop(pressure);
}
#[test]
fn asd_popup_storage_actual_capacity_is_bounded_even_when_text_is_tiny() {
    use std::sync::atomic::Ordering;
    let mut f=AsdEncodingFixture::new(); let pool=crate::transport_memory::global(); let before=pool.used.load(Ordering::Acquire);
    let size=crate::capture_text::MAX_LAYOUT+1; let quote=pool.take(size).unwrap();
    let mut text=String::with_capacity(size); text.push('p');
    let value=crate::transport_memory::adopt(&pool,text,[Some(quote),None]).unwrap();
    assert!(!crate::legacy_layout::native(&mut f.app,value));
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough));
    assert_eq!(pool.used.load(Ordering::Acquire),before);
}
#[test]
fn asd_popup_storage_history_keeps_native_text_and_height_contract() {
    let mut f=AsdEncodingFixture::new();
    assert!(crate::native_popup::prompt_history(&mut f.app));
    match &f.app.mode { crate::types::Mode::PopupMode { output,.. }=>assert_eq!(output,"(no prompt history)\n"), _=>panic!() }
    f.app.command_history=(0..100).map(|i| format!("public 界{}",i)).collect();
    let expected=f.app.command_history.iter().enumerate().map(|(i,c)|format!("{}: {}",i,c)).collect::<Vec<_>>().join("\n");
    assert!(crate::native_popup::prompt_history(&mut f.app));
    match &f.app.mode { crate::types::Mode::PopupMode { command,output,height,.. }=>{assert_eq!(command,"show-prompt-history");assert_eq!(output,&expected);assert_eq!(*height,40);},_=>panic!() }
}
#[test]
fn asd_popup_storage_history_low_pool_cannot_clone_a_large_command() {
    use std::sync::atomic::Ordering;
    let mut f=AsdEncodingFixture::new(); f.app.command_history.push("p".repeat(131072));
    let pool=crate::transport_memory::global();let before=pool.used.load(Ordering::Acquire);
    let pressure=pool.take(crate::transport_memory::LIMIT-before-16384).unwrap();
    let (result,largest)=crate::wire_json::allocation_probe::measure(||crate::native_popup::prompt_history(&mut f.app));
    assert!(!result);assert!(largest<16384);assert!(matches!(f.app.mode,crate::types::Mode::Passthrough));
    assert_eq!(pool.used.load(Ordering::Acquire),before+pressure.bytes());drop(pressure);
}
#[test]
fn asd_popup_storage_main_drain_has_a_finite_quantum_and_fifo_tail() {
    let mut f=AsdEncodingFixture::new();let (tx,rx)=std::sync::mpsc::channel();
    for n in 0..10 {tx.send((format!("public{}",n),format!("body{}",n))).unwrap();}
    f.app.run_shell_rx=Some(rx);
    assert_eq!(crate::native_popup::drain(&mut f.app),(2,true));
    match &f.app.mode {crate::types::Mode::PopupMode {command,output,..}=>{assert_eq!(command,"public1");assert_eq!(output,"body1");},_=>panic!()}
    for n in 2..10 {assert_eq!(f.app.run_shell_rx.as_ref().unwrap().try_recv().unwrap(),(format!("public{}",n),format!("body{}",n)));}
}
#[cfg(not(windows))]
#[test]
fn asd_popup_storage_legacy_process_exit_is_recorded_once_and_retires_on_close() {
    use crossterm::event::{KeyCode,KeyModifiers,KeyEvent};
    use std::sync::atomic::Ordering;
    let mut child=std::process::Command::new("/bin/sh").args(["-c","exit 0"]).spawn().unwrap();child.wait().unwrap();
    let mut f=AsdEncodingFixture::new();let pool=crate::transport_memory::global();let before=pool.used.load(Ordering::Acquire);
    crate::legacy_layout::popup(&mut f.app,"public".into(),"body".into());
    if let crate::types::Mode::PopupMode{process,..}=&mut f.app.mode {*process=Some(child);}else{panic!()}
    crate::input::handle_key(&mut f.app,KeyEvent::new(KeyCode::Char('x'),KeyModifiers::NONE)).unwrap();
    let first=match &f.app.mode {crate::types::Mode::PopupMode{output,process,..}=>{assert!(process.is_none());assert_eq!(output.matches("Process exited with status:").count(),1);output.clone()},_=>panic!()};
    crate::input::handle_key(&mut f.app,KeyEvent::new(KeyCode::Char('y'),KeyModifiers::NONE)).unwrap();
    match &f.app.mode {crate::types::Mode::PopupMode{output,..}=>assert_eq!(output,&first),_=>panic!()}
    crate::input::handle_key(&mut f.app,KeyEvent::new(KeyCode::Esc,KeyModifiers::NONE)).unwrap();
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough));assert_eq!(pool.used.load(Ordering::Acquire),before);
}
