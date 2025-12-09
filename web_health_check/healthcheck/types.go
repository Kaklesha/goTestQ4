package healthcheck

type Status string

const (
	Available Status = "available"
	NotAvailable Status = "not available"
)