package domain

const (
	DefaultPage    = 1
	DefaultPerPage = 20
	MaxPerPage     = 100
)

func NormalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = DefaultPage
	}
	if perPage < 1 {
		perPage = DefaultPerPage
	}
	if perPage > MaxPerPage {
		perPage = MaxPerPage
	}
	return page, perPage
}

func Offset(page, perPage int) int {
	return (page - 1) * perPage
}

func TotalPages(total, perPage int) int {
	if perPage <= 0 {
		return 0
	}
	if total == 0 {
		return 0
	}
	pages := total / perPage
	if total%perPage != 0 {
		pages++
	}
	return pages
}

func NormalizeSort(sort, order string, allowed map[string]string, defaultSort string) (column, direction string) {
	column = allowed[sort]
	if column == "" {
		column = allowed[defaultSort]
	}
	if order != "asc" && order != "desc" {
		direction = "desc"
	} else {
		direction = order
	}
	return column, direction
}
