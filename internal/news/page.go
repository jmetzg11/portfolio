package news

func Page(items []Item, cursor, size int) ([]Item, int) {
	if cursor < 0 || cursor >= len(items) {
		return nil, 0
	}
	end := min(cursor+size, len(items))
	if end == len(items) {
		return items[cursor:end], 0
	}
	return items[cursor:end], end
}
