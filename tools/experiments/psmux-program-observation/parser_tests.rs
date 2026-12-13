use vt100_psmux::Parser;
#[test]
fn same_screen_repeated_real_output_has_distinct_activity(){
 let mut p=Parser::new(4,20,0);p.process(b"X");let text=p.screen().contents();let a=p.program_observation().unwrap();
 p.process(b"\rX");assert_eq!(p.screen().contents(),text);assert!(p.program_observation().unwrap()[0]>a[0]);
 let b=p.program_observation().unwrap()[0];p.screen_mut().set_size(6,20);assert_eq!(p.program_observation().unwrap()[0],b);
}
#[test]
fn split_program_signal_and_osc_bel_terminator_keep_native_meaning(){
 let mut p=Parser::new(4,20,0);p.process(b"\x1b]7501;state=blocked:");p.process(b"app=codex:kind=permission\x07");
 let a=p.program_observation().unwrap();assert_eq!((a[4],a[5],a[6],a[1]),(3,3,1,0));
 p.process(b"\x07");assert_eq!(p.program_observation().unwrap()[1],1);
}
#[test]
fn frozen_snapshot_observes_live_state_but_not_live_pixels(){
 let mut p=Parser::new(4,20,0);p.process(b"BEFORE");let copy=p.snapshot();
 p.process(b"AFTER\x1b]7501;state=idle\x1b\\");assert_eq!(copy.program_observation().unwrap()[4],1);assert_eq!(copy.screen().contents(),"BEFORE");
}
