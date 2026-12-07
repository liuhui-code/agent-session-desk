// ASD original MIT. Legacy format owners never mint a CONTROL connection.
use crate::control_queue::Sender;
use crate::reply_flow::{Gate, Permit};
use std::sync::{Arc, LazyLock, atomic::{AtomicBool, Ordering}};
static LEGACY: LazyLock<Arc<Gate>> = LazyLock::new(|| Gate::new(8));
#[derive(Clone)]
pub enum Client { Control(Sender), Legacy(Arc<Legacy>) }
pub struct Legacy { failed: AtomicBool, commands: Arc<Gate>, _slot: Permit }
impl Client {
    pub fn control(client: &Sender) -> Self { Self::Control(client.clone()) }
    pub fn legacy() -> Option<Self> {
        Some(Self::Legacy(Arc::new(Legacy { _slot: LEGACY.enter()?,
            failed: AtomicBool::new(false), commands: Gate::new(64) })))
    }
    pub fn is_legacy(&self) -> bool { matches!(self, Self::Legacy(_)) }
    pub fn failed(&self) -> bool { match self {
        Self::Control(client) => client.failed(),
        Self::Legacy(client) => client.failed.load(Ordering::Acquire),
    }}
    pub fn closed(&self) -> bool { match self {
        Self::Control(client) => client.closed(), Self::Legacy(_) => self.failed(),
    }}
    pub fn close(&self) { match self {
        Self::Control(client) => client.close(),
        Self::Legacy(client) => client.failed.store(true, Ordering::Release),
    }}
    pub fn command(&self) -> Option<Permit> { match self {
        Self::Control(client) => client.command(),
        Self::Legacy(client) => (!self.failed()).then(|| client.commands.enter()).flatten(),
    }}
}
