package plugin

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"tools/protoc-gen-ts-client/internal/config"
	"tools/protoc-gen-ts-client/internal/generate"
	"tools/protoc-gen-ts-client/internal/naming"
	"tools/protoc-gen-ts-client/internal/render"
	"tools/protoc-gen-ts-client/internal/source"
)

// The wrapper client and index must be written exactly when at least one
// service exists, and only for the files protoc asked to generate.

func protoFile(name string, withService bool) *descriptorpb.FileDescriptorProto {
	pkg := strings.TrimSuffix(name, ".proto")
	file := &descriptorpb.FileDescriptorProto{
		Name:        proto.String(name),
		Package:     proto.String(pkg),
		Syntax:      proto.String("proto3"),
		Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/" + pkg + ";" + pkg + "pb")},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Empty")}},
	}
	if withService {
		file.Service = []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("ThingsService"),
			Method: []*descriptorpb.MethodDescriptorProto{{
				Name:       proto.String("Plain"),
				InputType:  proto.String("." + pkg + ".Empty"),
				OutputType: proto.String("." + pkg + ".Empty"),
			}},
		}}
	}
	return file
}

func runPlugin(t *testing.T, files ...*descriptorpb.FileDescriptorProto) []string {
	t.Helper()
	var names []string
	for _, file := range runPluginFiles(t, files...) {
		names = append(names, file.GetName())
	}
	return names
}

// runPluginFiles runs the plugin over files, generating every one of them, and returns the
// output files in the order the plugin wrote them.
func runPluginFiles(t *testing.T, files ...*descriptorpb.FileDescriptorProto) []*pluginpb.CodeGeneratorResponse_File {
	t.Helper()
	renderer, err := render.NewRenderer()
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	cfg := config.NewConfig()
	if err := cfg.Set("handler_context_module", "@example/sdk"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	tsPlugin := NewPlugin(source.NewReader(), generate.NewGenerator(renderer, naming.NewNaming(), cfg))

	var toGenerate []string
	for _, file := range files {
		toGenerate = append(toGenerate, file.GetName())
	}
	gen, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: toGenerate,
		Parameter:      proto.String("paths=source_relative"),
		ProtoFile:      files,
	})
	if err != nil {
		t.Fatalf("building plugin: %v", err)
	}
	if err := tsPlugin.Run(gen); err != nil {
		t.Fatalf("Run: %v", err)
	}
	response := gen.Response()
	if response.GetError() != "" {
		t.Fatalf("response error: %s", response.GetError())
	}
	return response.File
}

// TestRunImportsEachMessageFromItsDeclaringFile: the rpc's request and response messages live in
// two other proto files, one in the service's package and one in common.v1. Each type must be
// imported from the _pb module of the file that declares it, relative to the client's folder.
func TestRunImportsEachMessageFromItsDeclaringFile(t *testing.T) {
	common := &descriptorpb.FileDescriptorProto{
		Name:        proto.String("common/v1/common.proto"),
		Package:     proto.String("common.v1"),
		Syntax:      proto.String("proto3"),
		Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/common/v1;commonv1")},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Ref")}},
	}
	resource := &descriptorpb.FileDescriptorProto{
		Name:    proto.String("accounts/v1/resource_accounts.proto"),
		Package: proto.String("accounts.v1"),
		Syntax:  proto.String("proto3"),
		Options: &descriptorpb.FileOptions{GoPackage: proto.String("example.com/accounts/v1;accountsv1")},
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("CreateThingRequest")},
			{Name: proto.String("CreateThingResponse")},
		},
	}
	accounts := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("accounts/v1/accounts.proto"),
		Package:    proto.String("accounts.v1"),
		Syntax:     proto.String("proto3"),
		Dependency: []string{"accounts/v1/resource_accounts.proto", "common/v1/common.proto"},
		Options:    &descriptorpb.FileOptions{GoPackage: proto.String("example.com/accounts/v1;accountsv1")},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("ThingsService"),
			Method: []*descriptorpb.MethodDescriptorProto{
				{
					Name:       proto.String("Create"),
					InputType:  proto.String(".accounts.v1.CreateThingRequest"),
					OutputType: proto.String(".accounts.v1.CreateThingResponse"),
				},
				{
					Name:       proto.String("Lookup"),
					InputType:  proto.String(".common.v1.Ref"),
					OutputType: proto.String(".accounts.v1.CreateThingResponse"),
				},
			},
		}},
	}

	var client string
	for _, file := range runPluginFiles(t, common, resource, accounts) {
		if file.GetName() == "accounts/v1/accounts_client.ts" {
			client = file.GetContent()
		}
	}
	if client == "" {
		t.Fatal("accounts/v1/accounts_client.ts was not generated")
	}
	for _, want := range []string{
		"  CreateThingRequest,\n  CreateThingResponse,\n} from './resource_accounts_pb';",
		"  Ref,\n} from '../../common/v1/common_pb';",
		"  RefSchema,\n} from '../../common/v1/common_pb';",
	} {
		if !strings.Contains(client, want) {
			t.Errorf("client lacks the import block %q:\n%s", want, client)
		}
	}
}

func TestRunWritesPerServiceFilesThenWrapperAndIndex(t *testing.T) {
	got := runPlugin(t, protoFile("common.proto", false), protoFile("things.proto", true))
	want := []string{"things_client.ts", "things_service.ts", "client.ts", "index.ts"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("files = %v, want %v", got, want)
	}
}

func TestRunWithoutServicesWritesNothing(t *testing.T) {
	if got := runPlugin(t, protoFile("common.proto", false)); len(got) != 0 {
		t.Errorf("files = %v, want none", got)
	}
}
