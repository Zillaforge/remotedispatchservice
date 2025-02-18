package msgqueue

type nodeType uint8

const (
	static nodeType = iota // default
	root
	param
)

type methodRoutes map[string]*routeNode

type routeNode struct {
	basePath string
	path     string
	nType    nodeType
	handlers HandlersChain
	children map[string]*routeNode
}

func (n *routeNode) iterate(c *Context, paths []string) (err error) {
	if len(paths) == 0 {
		for _, hdr := range n.handlers {
			if err = hdr(c); err != nil {
				return err
			}
		}
		return nil
	}

	path := paths[0]
	for _, childNode := range n.children {
		if childNode.nType == param {
			c.params[childNode.path] = path
			return childNode.iterate(c, paths[1:])
		}
		if childNode.path == path {
			return childNode.iterate(c, paths[1:])
		}
	}

	return nil
}

func (n *routeNode) addRoute(paths []string, handlers HandlersChain) *routeNode {
	if len(paths) == 0 {
		return nil
	}
	path := paths[0]
	basePath := joinPaths(n.basePath, n.path)

	if len(paths) == 1 {
		return n.insertChild(path, basePath, handlers)
	}

	childNode, exist := n.children[path]
	if !exist {
		childNode = n.insertChild(path, basePath, nil)
	}

	return childNode.addRoute(paths[1:], handlers)
}

func (n *routeNode) insertChild(path string, basePath string, handlers HandlersChain) *routeNode {
	if len(path) == 0 {
		panic("invalid path")
	}

	child := &routeNode{
		basePath: basePath,
		handlers: handlers,
		children: make(map[string]*routeNode),
	}

	if n.isParamType(path) {
		child.path = path[1:]
		child.nType = param
	} else if path[0] != ':' {
		child.path = path
	} else {
		panic("invalid path")
	}

	n.children[path] = child
	return child
}

func (n *routeNode) isParamType(path string) bool {
	return len(path) > 1 && path[0] == ':'
}

func makeRoot() *routeNode {
	return &routeNode{
		basePath: "/",
		path:     "/",
		nType:    root,
		children: make(map[string]*routeNode),
	}
}
