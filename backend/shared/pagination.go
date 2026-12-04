package shared

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type Page struct {
	Number int
	Size   int
}

func NewPage(number, size int) Page {
	if number < 1 {
		number = 1
	}
	if size < 1 {
		size = DefaultPageSize
	}
	if size > MaxPageSize {
		size = MaxPageSize
	}
	return Page{Number: number, Size: size}
}

func (p Page) Offset() int { return (p.Number - 1) * p.Size }

type Paged[T any] struct {
	Items []T
	Total int
	Page  Page
}

// All walks every page of a paginated query and returns the combined items.
func All[T any](fetch func(Page) (Paged[T], error)) ([]T, error) {
	var items []T
	for page := NewPage(1, MaxPageSize); ; page = NewPage(page.Number+1, MaxPageSize) {
		result, err := fetch(page)
		if err != nil {
			return nil, err
		}
		items = append(items, result.Items...)
		if len(items) >= result.Total || len(result.Items) == 0 {
			return items, nil
		}
	}
}
