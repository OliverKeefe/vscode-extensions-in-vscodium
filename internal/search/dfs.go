package search

type Result struct {
	Path string
	Err  error
}

type fileGraph interface {
}

func (res *Result) DepthFirstSearch(g fileGraph) (Result, error) {
	panic("not implemented")
}
