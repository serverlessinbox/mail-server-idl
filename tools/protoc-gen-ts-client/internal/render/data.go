package render

// PbModuleImport is one protobuf module a client imports from and the messages it takes from it.
type PbModuleImport struct {
	Path     string
	Messages []string
}

// PbImportsData feeds the "pbImports" block. PbImport is the service's own protobuf module, which
// the client re-exports. Modules lists the module each request and response message is imported
// from, once per module, in the order the methods name them.
type PbImportsData struct {
	PbImport string
	Modules  []PbModuleImport
	// Requests names the request message of each method, once each, for the request-data aliases.
	Requests []string
}

// DocCommentData feeds the "docComment" block. Fallback is the single line
// used when Lines is empty.
type DocCommentData struct {
	Indent   string
	Lines    []string
	Fallback string
}

// RuntimeMethod is one non-streaming method of a service definition.
type RuntimeMethod struct {
	Name        string
	HandlerName string
	Input       string
	Output      string
}

// ServiceDefinitionData feeds the "serviceDefinition" block.
type ServiceDefinitionData struct {
	Imports     PbImportsData
	ServiceName string
	BasePath    string
	// HandlerContextModule is the module specifier HandlerContext is imported from.
	HandlerContextModule string
	Methods              []RuntimeMethod
}

// ClientMethodData feeds the "clientMethod" block.
type ClientMethodData struct {
	Name            string
	TSName          string
	Input           string
	Output          string
	OptionalRequest bool
	Doc             DocCommentData
}

// ServiceClientData feeds the "serviceClient" block. Imports lists every
// method of the service, Methods only the non-streaming ones.
type ServiceClientData struct {
	Imports    PbImportsData
	ClientName string
	Doc        DocCommentData
	Methods    []ClientMethodData
}

// WrapperServiceData is one service entry of the wrapper client.
type WrapperServiceData struct {
	ClientName string
	PropName   string
	Path       string
}

// WrapperClientData feeds the "wrapperClient" block.
type WrapperClientData struct {
	Services []WrapperServiceData
}

// IndexClientData is one client re-export of the index.
type IndexClientData struct {
	ClientName string
	ImportPath string
}

// IndexData feeds the "index" block. PbModules are the module specifiers re-exported with "export *".
type IndexData struct {
	Clients   []IndexClientData
	PbModules []string
}
