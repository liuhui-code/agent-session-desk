use super::Observer;
fn value(o:&mut Observer)->[u64;9]{o.publish();o.read().unwrap()}
#[test]
fn repeated_print_is_activity_without_screen_comparison(){let mut o=Observer::default();o.printable();let a=value(&mut o);o.printable();assert!(value(&mut o)[0]>a[0]);}
#[test]
fn working_survives_quiet_and_blocked_dominates_other_work(){
 let mut o=Observer::default();o.osc(&[b"7501",b"state=working:id=a"]);assert_eq!(value(&mut o)[4],2);
 o.osc(&[b"7501",b"state=blocked:kind=permission:id=a"]);let first=value(&mut o);assert_eq!((first[4],first[6]),(3,1));
 o.osc(&[b"7501",b"state=working:id=b"]);assert_eq!(value(&mut o)[3],first[3]);
 o.osc(&[b"7501",b"state=blocked:kind=permission:id=a"]);assert_eq!(value(&mut o)[3],first[3]);
 o.osc(&[b"7501",b"state=working:id=a"]);assert_eq!(value(&mut o)[4],2);
 o.osc(&[b"7501",b"state=clear"]);assert_eq!(value(&mut o)[4],0);
}
#[test]
fn copy_snapshot_keeps_live_signal_without_owning_history(){let mut live=Observer::default();let copy=live.clone();live.osc(&[b"7501",b"state=blocked:kind=question"]);live.publish();assert_eq!(copy.read().unwrap()[4],3);}
#[test]
fn prompt_clears_old_tasks_but_right_prompt_does_not(){let mut o=Observer::default();o.osc(&[b"7501",b"state=blocked"]);o.osc(&[b"133",b"A",b"k=r"]);assert_eq!(value(&mut o)[4],3);o.osc(&[b"133",b"A"]);let v=value(&mut o);assert_eq!((v[4],v[5]),(1,1));}
#[test]
fn progress_and_bell_are_distinct_from_approval(){let mut o=Observer::default();o.osc(&[b"9",b"4",b"3"]);assert_eq!(value(&mut o)[4],2);o.osc(&[b"9",b"4",b"4"]);assert_eq!(value(&mut o)[4],6);o.control(7);assert_eq!(value(&mut o)[1],1);o.osc(&[b"9",b"4",b"0"]);assert_eq!(value(&mut o)[4],0);}
#[test]
fn overflow_preserves_known_blocked_and_marks_incomplete(){let mut o=Observer::default();o.osc(&[b"7501",b"state=blocked:id=a"]);for i in 0..8{let s=format!("state=working:id=x{i}");o.osc(&[b"7501",s.as_bytes()]);}let v=value(&mut o);assert_eq!((v[4],v[7]),(3,1));}
#[test]
fn subtree_clear_and_malformed_report_do_not_resolve_other_tasks(){let mut o=Observer::default();o.osc(&[b"7501",b"state=blocked:id=a/b"]);o.osc(&[b"7501",b"state=working:id=x"]);o.osc(&[b"7501",b"state=idle:state=clear"]);assert_eq!(value(&mut o)[4],3);o.osc(&[b"7501",b"state=clear:id=a"]);assert_eq!(value(&mut o)[4],2);}
