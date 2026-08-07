package chi

import (
	"net/http"
	"strings"
)

// node is a radix trie node for the routing tree.
type node struct {
	// The routing pattern (e.g., "/users/{id}")
	pattern string

	// The raw tail of the pattern (the part after the parent's pattern)
	tail string

	// Parent node
	parent *node

	// Child nodes
	children []*node

	// Endpoint handlers indexed by method
	endpoints endpoints

	// Subroutes for mounted sub-routers
	subroutes Router

	// Whether this node is a wildcard (matches remaining path)
	isWildcard bool

	// Whether this node is a parameter node (contains {param})
	isParam bool

	// The parameter name (if isParam)
	paramName string

	// The static prefix (for non-param nodes)
	prefix string
}

// endpoints stores the handler and pattern for each method
type endpoints map[methodTyp]endpoint

type endpoint struct {
	pattern string
	handler http.Handler
}

// findPattern checks if a pattern exists in the tree
func (n *node) findPattern(pattern string) bool {
	return n.findPatternRecursive(pattern)
}

func (n *node) findPatternRecursive(pattern string) bool {
	if n.pattern == pattern {
		return true
	}
	for _, child := range n.children {
		if child.findPatternRecursive(pattern) {
			return true
		}
	}
	return false
}

// updateSubRoutes traverses the tree and applies fn to each mux
func (n *node) updateSubRoutes(fn func(subMux *Mux)) {
	for _, child := range n.children {
		child.updateSubRoutes(fn)
	}
}

// routes returns all routes in the tree
func (n *node) routes() []Route {
	var routes []Route
	for _, child := range n.children {
		for m, e := range child.endpoints {
			if m&mSTUB != 0 {
				continue
			}
			routes = append(routes, Route{Pattern: e.pattern, Handler: e.handler})
		}
		routes = append(routes, child.routes()...)
	}
	return routes
}

// InsertRoute inserts a route into the tree
func (n *node) InsertRoute(method methodTyp, pattern string, handler http.Handler) *node {
	// Remove trailing slash for consistency (except root)
	if len(pattern) > 1 && pattern[len(pattern)-1] == '/' {
		pattern = strings.TrimSuffix(pattern, "/")
	}

	// Check if this pattern already exists as a child
	for _, child := range n.children {
		if child.pattern == pattern {
			child.setEndpoint(method, pattern, handler)
			return child
		}
	}

	// Create a new node
	child := &node{
		pattern:   pattern,
		parent:    n,
		endpoints: endpoints{},
	}

	// Parse the pattern to determine node type
	child.parsePattern(pattern)

	// Determine the tail (the part unique to this node relative to parent)
	child.tail = pattern
	if n.pattern != "" && strings.HasPrefix(pattern, n.pattern) {
		child.tail = pattern[len(n.pattern):]
	}

	n.children = append(n.children, child)
	child.setEndpoint(method, pattern, handler)
	return child
}

// parsePattern analyzes a pattern and sets node properties
func (n *node) parsePattern(pattern string) {
	// Check for wildcard
	if strings.HasSuffix(pattern, "/*") || strings.HasSuffix(pattern, "*") {
		n.isWildcard = true
	}

	// Check for parameter in the last segment
	parts := strings.Split(pattern, "/")
	lastPart := parts[len(parts)-1]
	if len(lastPart) > 0 && lastPart[0] == '{' && lastPart[len(lastPart)-1] == '}' {
		n.isParam = true
		n.paramName = lastPart[1 : len(lastPart)-1]
	}

	// Set prefix for static matching
	n.prefix = pattern
}

// setEndpoint sets the handler for a given method
func (n *node) setEndpoint(method methodTyp, pattern string, handler http.Handler) {
	if n.endpoints == nil {
		n.endpoints = endpoints{}
	}
	n.endpoints[method] = endpoint{pattern: pattern, handler: handler}
}

// FindRoute searches the tree for a matching route and populates the context
// with URL parameters.
func (n *node) FindRoute(rctx *Context, method methodTyp, path string) (*node, endpoint, http.Handler) {
	// Try to match against this node's children
	for _, child := range n.children {
		if matched, node, h := child.match(rctx, method, path); matched {
			return node, endpoint{}, h
		}
	}
	return nil, endpoint{}, nil
}

// match attempts to match a path against this node
func (n *node) match(rctx *Context, method methodTyp, path string) (bool, *node, http.Handler) {
	// Try exact match first
	if n.pattern == path {
		// Check if there's a handler for this method
		if e, ok := n.endpoints[method]; ok {
			return true, n, e.handler
		}
		// Check for mALL (Handle without method)
		if e, ok := n.endpoints[mALL]; ok {
			return true, n, e.handler
		}
		// Check for stub (mount points)
		if e, ok := n.endpoints[mALL|mSTUB]; ok {
			return true, n, e.handler
		}
		// Method not allowed - check what methods are registered
		if len(n.endpoints) > 0 {
			rctx.methodNotAllowed = true
			for m := range n.endpoints {
				if m&mSTUB == 0 {
					rctx.methodsAllowed = append(rctx.methodsAllowed, m)
				}
			}
		}
		return false, nil, nil
	}

	// Try wildcard match (pattern ends with /*)
	if strings.HasSuffix(n.pattern, "/*") {
		prefix := strings.TrimSuffix(n.pattern, "/*")
		if path == prefix || strings.HasPrefix(path, prefix+"/") || (prefix == "" && strings.HasPrefix(path, "/")) {
			// Extract the wildcard value
			wildcardValue := ""
			if len(path) > len(prefix) {
				wildcardValue = path[len(prefix)+1:]
			}
			rctx.routeParams.Add("*", wildcardValue)
			rctx.URLParams.Add("*", wildcardValue)
			rctx.routePattern = n.pattern

			// Check for handler — try specific method first, then mALL, then stub
			if e, ok := n.endpoints[method]; ok {
				return true, n, e.handler
			}
			if e, ok := n.endpoints[mALL]; ok {
				return true, n, e.handler
			}
			if e, ok := n.endpoints[mALL|mSTUB]; ok {
				return true, n, e.handler
			}
		}
	}

	// Try pattern match with parameters
	if n.isParam {
		// Get the parent prefix
		parentPrefix := ""
		if n.parent != nil && n.parent.pattern != "" {
			parentPrefix = n.parent.pattern
		}

		// The prefix before the param segment
		paramPrefix := parentPrefix + "/"
		if !strings.HasPrefix(path, paramPrefix) {
			return false, nil, nil
		}

		// Extract the param value (everything up to the next / or end)
		remaining := path[len(paramPrefix):]
		paramValue := remaining
		if idx := strings.Index(remaining, "/"); idx >= 0 {
			paramValue = remaining[:idx]
		}

		// Check if the full path matches
		expectedPath := paramPrefix + paramValue
		if path == expectedPath {
			rctx.routeParams.Add(n.paramName, paramValue)
			rctx.URLParams.Add(n.paramName, paramValue)
			rctx.routePattern = n.pattern

			if e, ok := n.endpoints[method]; ok {
				return true, n, e.handler
			}
			if e, ok := n.endpoints[mALL]; ok {
				return true, n, e.handler
			}
		}
	}

	// Try matching with parameters in the pattern
	matched, paramValues := matchPattern(n.pattern, path)
	if matched {
		// Extract parameter names from pattern
		paramNames := extractParamNames(n.pattern)
		for i, name := range paramNames {
			if i < len(paramValues) {
				rctx.routeParams.Add(name, paramValues[i])
				rctx.URLParams.Add(name, paramValues[i])
			}
		}
		rctx.routePattern = n.pattern

		if e, ok := n.endpoints[method]; ok {
			return true, n, e.handler
		}
		if e, ok := n.endpoints[mALL]; ok {
			return true, n, e.handler
		}
		if e, ok := n.endpoints[mALL|mSTUB]; ok {
			return true, n, e.handler
		}
	}

	return false, nil, nil
}

// matchPattern checks if a path matches a pattern and extracts parameter values
func matchPattern(pattern, path string) (bool, []string) {
	patternParts := strings.Split(pattern, "/")
	pathParts := strings.Split(path, "/")

	if len(patternParts) != len(pathParts) {
		return false, nil
	}

	var params []string
	for i, pp := range patternParts {
		lp := pathParts[i]
		if len(pp) > 0 && pp[0] == '{' && pp[len(pp)-1] == '}' {
			// This is a parameter
			params = append(params, lp)
		} else if pp != lp {
			return false, nil
		}
	}
	return true, params
}

// extractParamNames extracts parameter names from a pattern like "/users/{id}"
func extractParamNames(pattern string) []string {
	var names []string
	parts := strings.Split(pattern, "/")
	for _, part := range parts {
		if len(part) > 0 && part[0] == '{' && part[len(part)-1] == '}' {
			names = append(names, part[1:len(part)-1])
		}
	}
	return names
}