package session

// Deletion is an explicit whole-Session review. History remains read-only;
// it never names a project path or an Agent's conversation storage.
type Deletion struct {
	Target       Session
	Runs         int
	Stamp        string
	StopRequired bool
}
