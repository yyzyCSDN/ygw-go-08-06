package txscope

type Isolation string

const (
	ReadCommitted Isolation = "read-committed"
	Serializable  Isolation = "serializable"
)

type Options struct {
	Isolation Isolation
	ReadOnly  bool
}
