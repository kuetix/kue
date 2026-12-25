module github.com/kuetix/kue

go 1.26.1

require (
	github.com/anare/filejsondb v1.0.0
	github.com/kuetix/authenticator v0.0.0-00010101000000-000000000000
	github.com/kuetix/container v0.1.0
	github.com/kuetix/engine v1.3.0
	github.com/kuetix/helpers v1.0.1
	github.com/kuetix/logger v1.0.0
	github.com/kuetix/reqlimit v0.0.0
	github.com/kuetix/social-oauth v0.0.0-00010101000000-000000000000
	github.com/kuetix/std-ai v0.2.0
	github.com/kuetix/std-amqp v0.0.0-00010101000000-000000000000
	github.com/kuetix/std-auth v1.0.0
	github.com/kuetix/std-broker v0.0.0-00010101000000-000000000000
	github.com/kuetix/std-cli v1.0.0
	github.com/kuetix/std-decision v0.1.0
	github.com/kuetix/std-fs v0.0.0
	github.com/kuetix/std-gateway v0.0.0
	github.com/kuetix/std-http v1.0.0
	github.com/kuetix/std-jsondb v0.1.0
	github.com/kuetix/std-kahadb v0.0.0
	github.com/kuetix/std-mysql v0.1.0
	github.com/kuetix/std-push v0.1.0
	github.com/kuetix/std-redis v0.1.0
	github.com/schollz/progressbar/v3 v3.19.1
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/term v0.48.0
	golang.org/x/text v0.44.0
)

require (
	filippo.io/edwards25519 v1.2.0 // indirect
	github.com/Azure/go-amqp v1.7.0 // indirect
	github.com/asaskevich/EventBus v0.0.0-20200907212545-49d423059eef // indirect
	github.com/boltdb/bolt v1.3.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/coder/websocket v1.8.15 // indirect
	github.com/expr-lang/expr v1.18.1 // indirect
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fxamacker/cbor/v2 v2.10.0 // indirect
	github.com/go-sql-driver/mysql v1.11.0 // indirect
	github.com/go-viper/mapstructure/v2 v2.5.0 // indirect
	github.com/go-webauthn/webauthn v0.18.2 // indirect
	github.com/go-webauthn/x v0.4.1 // indirect
	github.com/golang-jwt/jwt/v5 v5.4.0 // indirect
	github.com/google/go-tpm v0.9.8 // indirect
	github.com/google/jsonschema-go v0.4.4 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/hashicorp/go-hclog v1.6.3 // indirect
	github.com/hashicorp/go-immutable-radix v1.3.1 // indirect
	github.com/hashicorp/go-metrics v0.7.0 // indirect
	github.com/hashicorp/go-msgpack/v2 v2.1.5 // indirect
	github.com/hashicorp/golang-lru v1.0.2 // indirect
	github.com/hashicorp/raft v1.8.0 // indirect
	github.com/hashicorp/raft-boltdb/v2 v2.4.2 // indirect
	github.com/kuetix/std-core v1.0.0 // indirect
	github.com/kuetix/uuid v0.1.0 // indirect
	github.com/mark3labs/mcp-go v1.8.0 // indirect
	github.com/mattn/go-colorable v0.1.15 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/mitchellh/colorstring v0.0.0-20190213212951-d06e56a500db // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/philhofer/fwd v1.2.1 // indirect
	github.com/pnkj-kmr/simple-json-db v1.3.0 // indirect
	github.com/redis/go-redis/v9 v9.24.1 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/rs/cors v1.11.1 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/santhosh-tekuri/jsonschema/v6 v6.0.3 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.10.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/tinylib/msgp v1.6.5 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.etcd.io/bbolt v1.4.1 // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/crypto v0.60.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	gopkg.in/ini.v1 v1.68.0 // indirect
	rsc.io/qr v0.2.0 // indirect
)

replace github.com/kuetix/engine => ../engine

replace github.com/kuetix/std-core => ../packages/core

replace github.com/kuetix/std-cli => ../packages/cli

replace github.com/kuetix/std-auth => ../packages/auth

replace github.com/kuetix/std-http => ../packages/http

replace github.com/kuetix/std-ai => ../packages/ai

replace github.com/kuetix/std-decision => ../packages/decision

replace github.com/kuetix/std-jsondb => ../packages/jsondb

replace github.com/kuetix/std-mysql => ../packages/mysql

replace github.com/kuetix/std-push => ../packages/push

replace github.com/kuetix/std-redis => ../packages/redis

replace github.com/kuetix/social-oauth => ../packages/social-oauth

replace github.com/kuetix/std-amqp => ../packages/amqp

replace github.com/kuetix/std-fs => ../packages/fs

replace github.com/kuetix/std-kahadb => ../packages/kahadb

replace github.com/kuetix/authenticator => ../packages/authenticator

replace github.com/kuetix/reqlimit => ../packages/reqlimit

replace github.com/kuetix/std-gateway => ../packages/gateway

replace github.com/kuetix/std-broker => ../packages/broker
