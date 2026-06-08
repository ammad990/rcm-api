package misc

type DateFromToFilter struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	ValueFrom string `json:"value_from,omitempty"`
	ValueTo   string `json:"value_to,omitempty"`
}
