// ASD original MIT. One on-demand encoder per backend; join NEVER runs on Main.
use crate::transport_encode_queue::{Queue, MAX};
use crate::transport_endpoint_rpc::Request;
use crate::transport_endpoint_state::{error, Shared};
use crate::transport_memory::{global, Lease};
use crate::types::CtrlReq;
use crate::wire_record::Error;
use std::sync::{mpsc, Arc, Condvar, LazyLock, Mutex};
use std::thread::JoinHandle;
use std::time::Instant;

pub const STACK: usize = 512 * 1024;
pub struct Encoder {
    pub jobs: Arc<Queue<Box<Request>>>,
    audiences: Mutex<[Option<(u64, Arc<Shared>)>; MAX]>,
    _memory: Lease,
}
impl Encoder {
    fn new() -> Result<Arc<Self>, Error> {
        let memory = global()
            .take(std::mem::size_of::<Self>() + 2 * std::mem::size_of::<usize>())
            .ok_or_else(|| error("resource-limit"))?;
        let jobs = Queue::new(&global()).ok_or_else(|| error("resource-limit"))?;
        Ok(Arc::new(Self {
            jobs,
            audiences: Mutex::new([const { None }; MAX]),
            _memory: memory,
        }))
    }
    pub fn subscribe(&self, id: u64, shared: &Arc<Shared>) -> Result<(), Error> {
        if self.jobs.closed() {
            return Err(error("producer-ended"));
        }
        let mut a = self.audiences.lock().unwrap();
        let slot = a
            .iter_mut()
            .find(|v| v.is_none())
            .ok_or_else(|| error("resource-limit"))?;
        *slot = Some((id, shared.clone()));
        // A concurrent worker failure must not leave a newly attached audience
        // behind the failure snapshot. It will fail before worker startup.
        if self.jobs.closed() {
            slot.take();
            return Err(error("producer-ended"));
        }
        Ok(())
    }
    pub fn cancel(&self, id: u64) {
        self.jobs.cancel(id);
        let retired = {
            let mut a = self.audiences.lock().unwrap();
            a.iter_mut()
                .find(|v| v.as_ref().is_some_and(|(tag, _)| *tag == id))
                .and_then(Option::take)
        };
        drop(retired);
    }
    fn fail(&self) {
        self.jobs.close();
        let retired = {
            let mut a = self.audiences.lock().unwrap();
            std::mem::replace(&mut *a, [const { None }; MAX])
        };
        for (_, shared) in retired.into_iter().flatten() {
            shared.finish(Some(error("producer-ended")));
        }
    }
    #[cfg(test)]
    pub fn manual() -> Arc<Self> {
        Self::new().unwrap()
    }
}
struct Runtime {
    users: usize,
    encoder: Arc<Encoder>,
    worker: Option<JoinHandle<()>>,
    _stack: Lease,
}
enum Mode {
    Idle,
    Starting,
    Running(Runtime),
    Stopping,
}
struct Global {
    generation: u64,
    mode: Mode,
}
static GLOBAL: LazyLock<(Mutex<Global>, Condvar)> = LazyLock::new(|| {
    (
        Mutex::new(Global {
            generation: 0,
            mode: Mode::Idle,
        }),
        Condvar::new(),
    )
});
pub struct Attachment {
    pub encoder: Arc<Encoder>,
    generation: u64,
}
fn start(tx: &mpsc::Sender<CtrlReq>) -> Result<Runtime, Error> {
    let stack = global()
        .take(STACK + std::mem::size_of::<Runtime>())
        .ok_or_else(|| error("resource-limit"))?;
    let encoder = Encoder::new()?;
    let owner = encoder.clone();
    let tx = tx.clone();
    let worker = std::thread::Builder::new()
        .name("asd-v2-encode".into())
        .stack_size(STACK)
        .spawn(move || {
            let run = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
                while let Some((r, active)) = owner.jobs.pop() {
                    crate::transport_encode_work::encode(r, &tx);
                    drop(active);
                }
            }));
            if run.is_err() {
                owner.fail();
            }
        })
        .map_err(|_| error("encoder-start"))?;
    Ok(Runtime {
        users: 1,
        encoder,
        worker: Some(worker),
        _stack: stack,
    })
}
pub fn attach(tx: &mpsc::Sender<CtrlReq>, until: Instant) -> Result<Attachment, Error> {
    loop {
        let mut s = GLOBAL.0.lock().unwrap();
        if Instant::now() >= until {
            return Err(error("encoder-start-timeout"));
        }
        let generation = s.generation;
        match &mut s.mode {
            Mode::Running(r) => {
                if r.encoder.jobs.closed() {
                    return Err(error("producer-ended"));
                }
                r.users += 1;
                return Ok(Attachment {
                    encoder: r.encoder.clone(),
                    generation,
                });
            }
            Mode::Starting | Mode::Stopping => {
                let left = until.saturating_duration_since(Instant::now());
                let _guard = GLOBAL.1.wait_timeout(s, left).unwrap();
            }
            Mode::Idle => {
                s.generation = s
                    .generation
                    .checked_add(1)
                    .ok_or_else(|| error("sequence-exhausted"))?;
                let generation = s.generation;
                s.mode = Mode::Starting;
                drop(s);
                let result = start(tx);
                let mut s = GLOBAL.0.lock().unwrap();
                match result {
                    Ok(r) => {
                        let encoder = r.encoder.clone();
                        s.mode = Mode::Running(r);
                        drop(s);
                        GLOBAL.1.notify_all();
                        let a = Attachment {
                            encoder,
                            generation,
                        };
                        if Instant::now() >= until {
                            drop(a);
                            return Err(error("encoder-start-timeout"));
                        }
                        return Ok(a);
                    }
                    Err(e) => {
                        s.mode = Mode::Idle;
                        drop(s);
                        GLOBAL.1.notify_all();
                        return Err(e);
                    }
                }
            }
        }
    }
}
impl Drop for Attachment {
    fn drop(&mut self) {
        let retired = {
            let mut s = GLOBAL.0.lock().unwrap();
            if s.generation != self.generation {
                return;
            }
            let Mode::Running(r) = &mut s.mode else {
                return;
            };
            if r.users > 1 {
                r.users -= 1;
                return;
            }
            match std::mem::replace(&mut s.mode, Mode::Stopping) {
                Mode::Running(r) => r,
                _ => unreachable!(),
            }
        };
        // This owner exists ONLY on the endpoint's connection worker. Main's
        // Client/Request hold Encoder, never Attachment or a JoinHandle.
        retired.encoder.jobs.close();
        let mut retired = retired;
        if let Some(worker) = retired.worker.take() {
            let _ = worker.join();
        }
        drop(retired); // Requested stack credit retires after the ORIGINAL join.
        let mut s = GLOBAL.0.lock().unwrap();
        if s.generation == self.generation {
            s.mode = Mode::Idle;
        }
        drop(s);
        GLOBAL.1.notify_all();
    }
}
pub fn stats() -> String {
    let s = GLOBAL.0.lock().unwrap();
    match &s.mode {
        Mode::Idle => "encoder-phase=0 encoder-users=0".into(),
        Mode::Starting => "encoder-phase=1 encoder-users=0".into(),
        Mode::Stopping => "encoder-phase=3 encoder-users=0".into(),
        Mode::Running(r) => {
            let (active, queued) = r.encoder.jobs.snapshot();
            format!(
                "encoder-phase=2 encoder-users={} encoder-active={} encoder-queued={}",
                r.users,
                usize::from(active),
                queued
            )
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::sync::atomic::Ordering;
    use std::time::Duration;
    #[test]
    fn attachments_share_one_worker_and_last_join_retires_stack_and_queue() {
        let pool = global();
        let before = pool.used.load(Ordering::Acquire);
        let (tx, _rx) = mpsc::channel();
        let deadline = || Instant::now() + Duration::from_secs(1);
        assert!(attach(&tx, Instant::now()).is_err());
        let first = attach(&tx, deadline()).unwrap();
        let second = attach(&tx, deadline()).unwrap();
        assert!(Arc::ptr_eq(&first.encoder, &second.encoder));
        assert!(stats().contains("encoder-users=2"));
        assert!(pool.used.load(Ordering::Acquire) >= before + STACK);
        drop(first);
        assert!(stats().contains("encoder-users=1"));
        // A failed/closed executor cannot acquire another binding, even while
        // its original connection still retains the worker/stack owner.
        second.encoder.fail();
        assert!(matches!(attach(&tx, deadline()), Err(e) if e.reason == "producer-ended"));
        drop(second);
        assert_eq!(stats(), "encoder-phase=0 encoder-users=0");
        assert_eq!(pool.used.load(Ordering::Acquire), before);
        let reopened = attach(&tx, deadline()).unwrap();
        drop(reopened);
        assert_eq!(pool.used.load(Ordering::Acquire), before);
    }
}
