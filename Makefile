proto:
	cd broker/proto && protoc --go_out=. --go-grpc_out=. broker.proto
	cd parisio/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd falabellox/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd riploy/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd nodo1/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd nodo2/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd nodo3/proto && protoc --go_out=. --go-grpc_out=. datos.proto
	cd consumidor1/proto && protoc --go_out=. --go-grpc_out=. datos.proto