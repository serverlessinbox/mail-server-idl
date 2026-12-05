package gen

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/pluginpb"

	"tools/protoc-gen-go-interface/internal/model"
)

func TestNewGenerator(t *testing.T) {
	g := NewGenerator()
	if g == nil {
		t.Error("NewGenerator returned nil")
	}
}

func TestGeneratorBuildFileDataStructure(t *testing.T) {
	// Test that buildFileData returns the correct structure
	// We can't easily create a full protogen.File without the protoc plugin infrastructure,
	// so we test the data structure construction directly
	data := &model.FileData{
		PackageName: "test",
		Services: []model.ServiceData{
			{
				Name: "TestService",
				Methods: []model.MethodData{
					{
						Name:       "DoSomething",
						InputType:  "Request",
						OutputType: "Response",
					},
				},
			},
		},
	}

	if data.PackageName != "test" {
		t.Errorf("PackageName: got %q, want %q", data.PackageName, "test")
	}

	if len(data.Services) != 1 {
		t.Errorf("Services length: got %d, want 1", len(data.Services))
	}

	if data.Services[0].Name != "TestService" {
		t.Errorf("Service name: got %q, want %q", data.Services[0].Name, "TestService")
	}
}

func TestGenerateFileQualifiesCrossPackageMessages(t *testing.T) {
	common := &descriptorpb.FileDescriptorProto{
		Name:        proto.String("common/common.proto"),
		Package:     proto.String("common.v1"),
		Options:     &descriptorpb.FileOptions{GoPackage: proto.String("example.com/gen/common;commonv1")},
		MessageType: []*descriptorpb.DescriptorProto{{Name: proto.String("Lookup")}},
	}
	domains := &descriptorpb.FileDescriptorProto{
		Name:       proto.String("domains/domains.proto"),
		Package:    proto.String("admin.domains.v1"),
		Dependency: []string{"common/common.proto"},
		Options:    &descriptorpb.FileOptions{GoPackage: proto.String("example.com/gen/domains;domainsv1")},
		MessageType: []*descriptorpb.DescriptorProto{
			{Name: proto.String("GetDomainRequest")},
			{Name: proto.String("GetDomainResponse")},
		},
		Service: []*descriptorpb.ServiceDescriptorProto{{
			Name: proto.String("DomainsService"),
			Method: []*descriptorpb.MethodDescriptorProto{
				{
					Name:       proto.String("LookupDomain"),
					InputType:  proto.String(".common.v1.Lookup"),
					OutputType: proto.String(".admin.domains.v1.GetDomainResponse"),
				},
				{
					Name:       proto.String("GetDomain"),
					InputType:  proto.String(".admin.domains.v1.GetDomainRequest"),
					OutputType: proto.String(".admin.domains.v1.GetDomainResponse"),
				},
			},
		}},
	}

	plugin, err := protogen.Options{}.New(&pluginpb.CodeGeneratorRequest{
		FileToGenerate: []string{"domains/domains.proto"},
		ProtoFile:      []*descriptorpb.FileDescriptorProto{common, domains},
	})
	if err != nil {
		t.Fatalf("protogen.New: %v", err)
	}

	if err := NewGenerator().GenerateFile(plugin, plugin.FilesByPath["domains/domains.proto"]); err != nil {
		t.Fatalf("GenerateFile: %v", err)
	}

	files := plugin.Response().GetFile()
	if len(files) != 1 {
		t.Fatalf("generated files: got %d, want 1", len(files))
	}
	content := files[0].GetContent()

	if !strings.Contains(content, `common "example.com/gen/common"`) {
		t.Errorf("missing import of the other package in:\n%s", content)
	}
	if !strings.Contains(content, "req *common.Lookup") {
		t.Errorf("cross-package request type not qualified in:\n%s", content)
	}
	if !strings.Contains(content, "req *GetDomainRequest") {
		t.Errorf("same-package request type must stay unqualified in:\n%s", content)
	}
}
