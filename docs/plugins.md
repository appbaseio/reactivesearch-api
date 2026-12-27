# Plugins

ReactiveSearch API is made of **plugins**, which are compiled into the server. Each one adds a feature, such as authentication, access control, query rules or analytics, on top of Elasticsearch.

A plugin can be a service of its own. It can have its own routes, as long as they don't overlap with those of other plugins, its own chain of middleware, and its own database. For example, plugins can offer services that work with more than one database. Each plugin handles its own request lifecycle.

A plugin doesn't need routes. It can be middleware that other plugins use, with or without a database, as long as the plugins don't depend on each other in a circle.

## File structure

For brevity, all the plugins should (but is not restricted to) follow the following file structure that outline the individual functionalities of each plugin component:

* `routes.go`: Defines a list of routes to interact with the entities and logic that is handled by the plugin.
* `handlers.go`: Defines the respective handlers for the routes handled by the plugin.
* `dao.go`: Plugins might probably require to retain and manage some configuration or information provided by the user. 
	This file should contain the *database access object* that is required to interact with the data store of your choice.
* `middleware.go`: Defines middleware or *chain* of middleware required to wrap the handlers to perform operations before the request is actually served.
* `plugin_name.go`: This is the core of the plugin. This is where the plugin gets registered to Arc.

These are the main components that plugins usually deal with, however a plugin is not restricted to these files structure strictly.

## Implementing a custom plugin

We will consider creating a simple `greeter` plugin that handles the route `GET /greet` and returns a simple greeting message in response to the request.

### 1. Create a package and a type that implements the plugin interface

Following the above directory structure we will create the following required files in a separate Go package called `greeter`:
```
greeter
├── greeter.go
├── routes.go
└── handlers.go
```
The `greeter.go` would be responsible for implementing the `Plugin` interface and registering itself as a plugin to the Arc. The `Plugin` interface has five methods that a type must implement in order to register itself as a plugin:

- `greeter.go`
		
	```go
	package greeter

	import (
		"fmt"
	
		"github.com/appbaseio/reactivesearch-api/middleware"
		"github.com/appbaseio/reactivesearch-api/plugins"
	)

	const pluginName = "greeter"

	type Greeter struct {
		message string
	}

	// Name returns the name of the plugin. Name of the plugin must be
	// unique as it is the name of the plugin that is used as a key
	// to identify a plugin in the plugins map.
	func (g *Greeter) Name() string {
		return pluginName	
	}

	// InitFunc returns the plugin's setup function that is executed
	// before the plugin routes are loaded in the router.
	func (g *Greeter) InitFunc() error {
		fmt.Printf("%s: initializing plugin...", pluginName)
		return nil	
	}

	// Routes returns the http routes that a plugin handles or is
	// associated with.
	func (g *Greeter) Routes() []plugins.Route {
		return g.routes()
	}

	// ESMiddleware returns middleware to run on Elasticsearch requests.
	func (g *Greeter) ESMiddleware() []middleware.Middleware {
		return []middleware.Middleware{}
	}

	// RSMiddleware returns middleware to run on query API requests.
	func (g *Greeter) RSMiddleware() []middleware.Middleware {
		return []middleware.Middleware{}
	}

	// Instance returns the one instance of the plugin.
	func Instance() *Greeter {
		return &greeter
	}

	var greeter = Greeter{message: "Hello!"}
	```

### 2. Define the routes

Define a list of routes that the plugin aims to handle.
- `routes.go`

	```go
	package greeter

	import (
	 	"net/http"
 	
  		"github.com/appbaseio/reactivesearch-api/plugins"
	)
	
	func (g *Greeter) routes() []plugins.Route {
		return []plugins.Route{	
			{
				Name: "Get greetings",
				Methods: []string{http.MethodGet},
				Path: "/greet",
				HandlerFunc: g.greetHandler(),
				Description: "Send greetings",
			},
		}
	}
	```
	
### 3. Implement the handlers

In `handlers.go` implement a method that returns a `http.HandlerFunc` which encapsulates the custom logic to handle a specific route or a set of routes.
- `handlers.go`
	```go
	package greeter 

	import "net/http"

	func (g *Greeter) greetHandler() http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(g.message))
		}
	}
	```

### 4. Register your plugin

Put the plugin's folder inside `plugins`. Then add it in `main.go`:

- import the `greeter` package
- add `"greeter.so"` to `sequencedPlugins`, which sets the order plugins load in
- add a case for `"greeter.so"` to `getPlugin` that returns `greeter.Instance()`

The names end in `.so`, but plugins are compiled into the server, not loaded from files.

Use `InitFunc` for anything the plugin needs before it handles requests, such as reading environment variables or creating an index.
