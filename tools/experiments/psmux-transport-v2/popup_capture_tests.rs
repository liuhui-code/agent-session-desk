// ASD original MIT. Actual Main overlay entry; no OS popup, fixture pixels only.
#[test]
fn asd_popup_capture_busy_pty_cannot_wait_on_main_or_publish_blank_rows() {
    use std::{sync::{Arc,Barrier},time::{Instant,Duration}};
    let mut f=AsdEncodingFixture::new();let popup=proxy_pane(42,8,40);let parser=popup.term.clone();
    f.app.mode=crate::types::Mode::PopupMode {command:"public".into(),output:String::new(),text_memory:None,
        process:None,width:40,height:8,close_on_exit:false,popup_pane:Some(popup),scroll_offset:0};
    let ready=Arc::new(Barrier::new(2));let entered=ready.clone();
    let worker=std::thread::spawn(move||{let _held=parser.lock().unwrap();entered.wait();std::thread::sleep(Duration::from_millis(400));});
    ready.wait();let start=Instant::now();let good=crate::server::asd_popup_capture_probe(&f.app);let elapsed=start.elapsed();worker.join().unwrap();
    eprintln!("native_popup_parser_hold_ms=400 main_capture_us={} returned_success={}",elapsed.as_micros(),good);
    assert!(elapsed<Duration::from_millis(30),"popup capture waited on Main");assert!(!good,"busy popup became blank success");
    assert!(crate::server::asd_popup_capture_probe(&f.app));
}
#[test]
fn asd_popup_capture_menu_key_is_json_data_not_an_unescaped_character() {
    let mut f=AsdEncodingFixture::new();
    f.app.mode=crate::types::Mode::MenuMode {menu:crate::types::Menu {title:"public".into(),
        items:vec![crate::types::MenuItem{name:"entry".into(),key:Some('"'),command:"literal".into(),is_separator:false}],selected:0,x:None,y:None}};
    let fragment=crate::popup::serialize_popup_overlay(&f.app);
    let json=format!("{{{}}}",fragment.trim_start_matches(','));
    let decoded=serde_json::from_str::<serde_json::Value>(&json);
    assert!(decoded.is_ok(),"native menu produced invalid JSON; body omitted");
    assert_eq!(decoded.unwrap()["menu_items"][0]["key"],"\"");
}
#[test]
fn asd_popup_capture_all_menu_key_classes_are_lossless_json_data() {
    for key in ['"','\\','\n','\0','\u{8}','\u{c}','界','🙂','a'] {
        let mut f=AsdEncodingFixture::new();
        f.app.mode=crate::types::Mode::MenuMode {menu:crate::types::Menu {title:"public".into(),
            items:vec![crate::types::MenuItem{name:"entry 界".into(),key:Some(key),command:"literal \\\"🙂".into(),is_separator:false}],selected:0,x:None,y:None}};
        let value=crate::server::asd_popup_capture_value(&f.app).unwrap();
        let decoded:serde_json::Value=serde_json::from_str(&format!("{{{}}}",value.trim_start_matches(','))).unwrap();
        assert_eq!(decoded["menu_items"][0]["key"],key.to_string());
        assert_eq!(decoded["menu_items"][0]["command"],"literal \\\"🙂");
    }
}
#[test]
fn asd_popup_capture_work_rejection_precedes_serialization_and_keeps_original_mode() {
    let mut f=AsdEncodingFixture::new();
    f.app.mode=crate::types::Mode::ConfirmMode {prompt:"p".repeat(4*1024*1024+1),command:"public".into(),input:String::new()};
    let (value,largest)=crate::wire_json::allocation_probe::measure(||crate::server::asd_popup_capture_value(&f.app));
    assert_eq!(value.err().unwrap().kind(),std::io::ErrorKind::OutOfMemory);assert_eq!(largest,0);
    assert!(matches!(f.app.mode,crate::types::Mode::ConfirmMode{..}));
}
#[test]
fn asd_popup_capture_pool_failure_is_whole_and_leaves_no_output_quote() {
    use std::sync::atomic::Ordering;
    let f=AsdEncodingFixture::new();let pool=crate::transport_memory::global();let before=pool.used.load(Ordering::Acquire);
    let pressure=pool.take(crate::transport_memory::LIMIT-before-16384).unwrap();
    let (value,largest)=crate::wire_json::allocation_probe::measure(||crate::server::asd_popup_capture_value(&f.app));
    assert_eq!(value.err().unwrap().kind(),std::io::ErrorKind::OutOfMemory);assert_eq!(largest,0);
    assert_eq!(pool.used.load(Ordering::Acquire),before+pressure.bytes());drop(pressure);
    let value=crate::server::asd_popup_capture_value(&f.app).unwrap();assert!(!value.failed());
    assert!(pool.used.load(Ordering::Acquire)>before);drop(value);assert_eq!(pool.used.load(Ordering::Acquire),before);
}
#[test]
fn asd_popup_capture_expired_status_does_not_spend_active_work_budget() {
    use std::time::{Instant,Duration};
    let mut f=AsdEncodingFixture::new();
    f.app.status_message=Some(("p".repeat(4*1024*1024+1),Instant::now()-Duration::from_secs(1),Some(1)));
    let value=crate::server::asd_popup_capture_value(&f.app).unwrap();assert!(!value.contains("status_message"));
    f.app.status_message.as_mut().unwrap().2=Some(0);
    assert_eq!(crate::server::asd_popup_capture_value(&f.app).err().unwrap().kind(),std::io::ErrorKind::OutOfMemory);
}
#[test]
fn asd_popup_capture_static_line_offset_and_pty_geometry_have_complete_limits() {
    let mut f=AsdEncodingFixture::new();
    crate::legacy_layout::popup(&mut f.app,"public".into(),"x\n".repeat(65536));
    assert!(matches!(f.app.mode,crate::types::Mode::Passthrough),"unaddressable text replaced the original Mode");
    assert!(crate::server::asd_popup_capture_value(&f.app).is_ok());
    // Also keep the capture guard for pre-existing/native externally installed
    // state: the constructor now correctly refuses to create this fixture.
    f.app.mode=crate::types::Mode::PopupMode {command:"public".into(),output:"x\n".repeat(65536),text_memory:None,
        process:None,width:40,height:8,close_on_exit:false,popup_pane:None,scroll_offset:0};
    assert_eq!(crate::server::asd_popup_capture_value(&f.app).err().unwrap().kind(),std::io::ErrorKind::OutOfMemory);
    f.app.mode=crate::types::Mode::PopupMode {command:"public".into(),output:String::new(),text_memory:None,
        process:None,width:503,height:202,close_on_exit:false,popup_pane:Some(proxy_pane(42,8,40)),scroll_offset:0};
    assert_eq!(crate::server::asd_popup_capture_value(&f.app).err().unwrap().kind(),std::io::ErrorKind::OutOfMemory);
}
#[test]
fn asd_popup_capture_static_unicode_and_live_cursor_survive_the_main_wrapper() {
    let mut f=AsdEncodingFixture::new();
    crate::legacy_layout::popup(&mut f.app,"public 界".into(),"first \\\"🙂\nsecond".into());
    let value=crate::server::asd_popup_capture_value(&f.app).unwrap();
    let decoded:serde_json::Value=serde_json::from_str(&format!("{{{}}}",value.trim_start_matches(','))).unwrap();
    assert_eq!(decoded["popup_command"],"public 界");assert_eq!(decoded["popup_lines"],serde_json::json!(["first \\\"🙂","second"]));
    let popup=proxy_pane(42,8,40);popup.term.lock().unwrap().process(b"\x1b[3;4Hpublic");
    f.app.mode=crate::types::Mode::PopupMode {command:"pty".into(),output:String::new(),text_memory:None,
        process:None,width:42,height:10,close_on_exit:false,popup_pane:Some(popup),scroll_offset:0};
    let value=crate::server::asd_popup_capture_value(&f.app).unwrap();
    let decoded:serde_json::Value=serde_json::from_str(&format!("{{{}}}",value.trim_start_matches(','))).unwrap();
    assert_eq!(decoded["popup_has_pty"],true);assert_eq!(decoded["popup_cursor_row"],2);assert_eq!(decoded["popup_cursor_col"],9);
    assert_eq!(decoded["popup_rows"].as_array().unwrap().len(),8);
}
#[test]
fn asd_popup_capture_floating_parser_is_nonblocking_and_keeps_title_cursor() {
    use std::{sync::{Arc,Barrier},time::{Instant,Duration}};
    let mut f=AsdEncodingFixture::new();let pane=proxy_pane(42,8,40);let parser=pane.term.clone();
    parser.lock().unwrap().process(b"\x1b[2;3Hpublic");
    f.app.windows[0].floating.push(crate::types::FloatingPane {pane,x:3,y:4,w:42,h:10,border:"double".into(),id:142,title:"title 界\"".into(),position:None});
    f.app.windows[0].floating_focus=Some(0);
    let ready=Arc::new(Barrier::new(2));let entered=ready.clone();
    let worker=std::thread::spawn(move||{let _held=parser.lock().unwrap();entered.wait();std::thread::sleep(Duration::from_millis(400));});
    ready.wait();let start=Instant::now();let result=crate::server::asd_popup_capture_value(&f.app);let elapsed=start.elapsed();worker.join().unwrap();
    eprintln!("native_float_parser_hold_ms=400 main_capture_us={} returned_success={}",elapsed.as_micros(),result.is_ok());
    assert!(elapsed<Duration::from_millis(30));assert_eq!(result.err().unwrap().kind(),std::io::ErrorKind::WouldBlock);
    let value=crate::server::asd_popup_capture_value(&f.app).unwrap();
    let decoded:serde_json::Value=serde_json::from_str(&format!("{{{}}}",value.trim_start_matches(','))).unwrap();
    assert_eq!(decoded["floats"][0]["title"],"title 界\"");assert_eq!(decoded["floats"][0]["focused"],true);
    assert_eq!(decoded["floats"][0]["cursor_row"],1);assert_eq!(decoded["floats"][0]["cursor_col"],8);
    assert_eq!(decoded["floats"][0]["rows"].as_array().unwrap().len(),8);
}
