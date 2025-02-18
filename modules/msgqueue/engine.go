package msgqueue

import (
	"strings"

	cliCom "pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"
)

type Engine struct {
	RouterGroup
	handlers    HandlersChain
	errHandlers HandlersChain
	endRoutes   methodRoutes
}

var _ IRouter = (*Engine)(nil)

func NewEngine() *Engine {
	newEngine := &Engine{
		endRoutes: make(methodRoutes, 0),
	}
	newEngine.engine = newEngine
	return newEngine
}

func (e *Engine) iterate(c *Context) (err error) {
	for _, hdr := range e.handlers {
		if err = hdr(c); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) errIterate(c *Context) (err error) {
	for _, hdr := range e.errHandlers {
		if err = hdr(c); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) addRoute(method, path string, handlers HandlersChain) {
	root, exist := e.endRoutes[method]
	if !exist {
		root = makeRoot()
		e.endRoutes[method] = root
	}

	splitPath := (EndRouteKey)(path).SplitPath()
	root.addRoute(splitPath, handlers)
}

func (e *Engine) execEndRoute(c *Context) (err error) {
	method := strings.ToUpper(c.Method)
	if root, exist := e.endRoutes[method]; exist {
		splitPath := c.EndRoute.SplitPath()
		return root.iterate(c, splitPath)
	}
	return nil
}

func (e *Engine) Consume(queueName string) func(cliCom.Headers, cliCom.Body) error {
	// Auto-Add Execute End-Route
	e.Use(e.execEndRoute)
	return func(header cliCom.Headers, body cliCom.Body) error {
		c := &Context{
			QueueName: queueName,
			EndRoute:  EndRouteKey(""),
			RawHeader: header,
			RawBody:   body,
			params:    make(map[string]string),
		}

		if err := e.iterate(c); err != nil {
			e.errIterate(c)
			return err
		}
		return nil
	}
}

func (e *Engine) ErrorHandler(handlers ...HandlerFunc) {
	e.errHandlers = handlers
}
