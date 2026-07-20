package files

// FileGraph is a map of file name (vertex) and it's path (edges).
type FileGraph map[string][]string

// NewFileGraph creates and initializes a pointer to a new FileGraph.
func NewFileGraph() *FileGraph {
	fg := make(FileGraph)
	return &fg
}

func (fg FileGraph) Add(vertex string, edges ...string) {
	fg[vertex] = append(fg[vertex], edges...)
}
