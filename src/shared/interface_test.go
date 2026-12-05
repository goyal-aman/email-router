package shared_test

import (
	"net"
	"net/rpc"
	"reflect"
	"testing"

	"github.com/goyal-aman/mailmux/src/shared"
	"github.com/goyal-aman/mailmux/src/types"
)

type recordingSelector struct {
	gotDownstreams []types.Downstream
	gotMetadata    types.Metadata
}

func (r *recordingSelector) Select(downstreams []types.Downstream, metadata types.Metadata) ([]types.Downstream, error) {
	r.gotDownstreams = downstreams
	r.gotMetadata = metadata
	return downstreams, nil
}

func TestSelectorRPCPassesMetadata(t *testing.T) {
	impl := &recordingSelector{}
	srv := rpc.NewServer()
	if err := srv.RegisterName("Plugin", &shared.SelectorRPCServer{Impl: impl}); err != nil {
		t.Fatalf("failed to register RPC server: %v", err)
	}

	serverConn, clientConn := net.Pipe()
	defer serverConn.Close()
	defer clientConn.Close()

	go srv.ServeConn(serverConn)

	client := rpc.NewClient(clientConn)
	defer client.Close()

	pluginClient, err := (&shared.SelectorPlugin{}).Client(nil, client)
	if err != nil {
		t.Fatalf("failed to create plugin client: %v", err)
	}
	selector := pluginClient.(shared.Selector)

	downstreams := []types.Downstream{
		{Addr: "smtp.example.com:587", User: "ds1@example.com", Pass: "secret"},
	}
	metadata := types.Metadata{
		From:   "sender@example.com",
		To:     []string{"rcpt1@example.com", "rcpt2@example.com"},
		Origin: "user@example.com",
	}

	got, err := selector.Select(downstreams, metadata)
	if err != nil {
		t.Fatalf("Select returned error: %v", err)
	}

	if !reflect.DeepEqual(got, downstreams) {
		t.Errorf("returned downstreams = %+v, want %+v", got, downstreams)
	}
	if !reflect.DeepEqual(impl.gotDownstreams, downstreams) {
		t.Errorf("server received downstreams = %+v, want %+v", impl.gotDownstreams, downstreams)
	}
	if !reflect.DeepEqual(impl.gotMetadata, metadata) {
		t.Errorf("server received metadata = %+v, want %+v", impl.gotMetadata, metadata)
	}
}
