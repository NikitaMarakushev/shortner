package link

type ListItem struct {
	Link
	ID     int64 `json:"-"`
	Active bool  `json:"active"`
}
