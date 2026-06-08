# Creating and Updating Protobuf Files

Steps to create and update protobuf files for gRPC services.

## 1. Create a New Protobuf File
To create a new protobuf file, follow these steps:

1. Create a new file in the `download-grpc` directory with a `.proto` extension, e.g., `arp.proto`.
2. Define the package and import necessary dependencies.
3. Define the service and its RPC methods.

## Example of a Protobuf File

```protobuf
syntax = "proto3";
package downloadArAging;

option go_package = "github.com/AR-Proactive/workflows-api/download-gprc";

message Request {
    string filters = 1;
    string companyId = 2;
    string userId = 3;
    string fileType = 4;
}

message Response {
    string filename = 1;
    bytes file = 2;
}

service DownloadArAgingService {
    rpc SendMessage(Request) returns (Response);
}
```

4. Save the file.
5. Generate the Go code from the protobuf file using the `protoc` command.

```bash
protoc --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  download-grpc/arp.proto
```