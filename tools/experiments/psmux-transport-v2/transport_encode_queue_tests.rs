use super::*;
use std::sync::atomic::Ordering;
#[test]
fn active_and_queued_share_the_four_job_limit() {
    let p = Pool::new(4096);
    let q = Queue::new(&p).unwrap();
    q.push(1, 1).unwrap();
    let (_, active) = q.pop().unwrap();
    for i in 2..=MAX {
        q.push(i as u64, i).unwrap();
    }
    assert!(matches!(q.push(5, 5), Err((5, "resource-limit"))));
    drop(active);
    assert!(q.push(5, 5).is_ok());
    q.close();
    drop(q);
    assert_eq!(p.used.load(Ordering::Acquire), 0);
}
#[test]
fn cancelled_head_does_not_reorder_survivors_or_own_active_work() {
    let p = Pool::new(4096);
    let q = Queue::new(&p).unwrap();
    for n in 1..=4 {
        q.push(n, n).unwrap();
    }
    q.cancel(2);
    for n in [1, 3, 4] {
        let (v, active) = q.pop().unwrap();
        assert_eq!(v, n);
        q.cancel(n);
        drop(active);
    }
    q.close();
    assert!(q.pop().is_none());
}
#[test]
fn prepayment_allows_execution_at_a_full_pool_and_close_retains_active_owner() {
    let bytes = std::mem::size_of::<Queue<Lease>>() + 2 * std::mem::size_of::<usize>();
    let p = Pool::new(bytes + 128);
    let q = Queue::new(&p).unwrap();
    let data = p.take(128).unwrap();
    assert!(p.take(1).is_none());
    assert!(q.push(1, data).is_ok());
    let (data, active) = q.pop().unwrap();
    q.close();
    assert_eq!(q.snapshot(), (true, 0));
    assert_eq!(p.used.load(Ordering::Acquire), bytes + 128);
    drop(data);
    drop(active);
    drop(q);
    assert_eq!(p.used.load(Ordering::Acquire), 0);
}
