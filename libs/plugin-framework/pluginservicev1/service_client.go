package pluginservicev1

import (
	"fmt"
	"os"
	"strconv"

	"github.com/newstack-cloud/bluelink/libs/plugin-framework/plugintelemetry"
	grpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NewEnvServiceClient creates a new plugin service client
// from the current environment.
func NewEnvServiceClient() (ServiceClient, func(), error) {
	servicePort := os.Getenv("BLUELINK_BUILD_ENGINE_PLUGIN_SERVICE_PORT")
	if servicePort == "" {
		servicePort = strconv.Itoa(DefaultPort)
	}

	conn, err := grpc.NewClient(
		fmt.Sprintf("127.0.0.1:%s", servicePort),
		grpc.WithTransportCredentials(
			insecure.NewCredentials(),
		),
		// The call back into the engine carries the plugin's context too, so that a
		// plugin reaching another plugin through the host produces one trace rather
		// than two halves of one. Inert until a plugin process installs a propagator.
		grpc.WithUnaryInterceptor(plugintelemetry.UnaryClientInterceptor()),
	)
	if err != nil {
		return nil, nil, err
	}

	client := NewServiceClient(conn)
	close := func() {
		conn.Close()
	}
	return client, close, nil
}
