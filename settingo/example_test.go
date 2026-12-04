package settingo_test

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Attumm/settingo/settingo"
)

func ExampleNewSettings_struct() {
	type ServerConfig struct {
		Host        string            `settingo:"Bind address"`
		Port        int               `settingo:"Listen port; options=80,443,8080,9090"`
		ReadTimeout time.Duration     `settingo:"HTTP read timeout"`
		APIKey      string            `settingo:"Service API key; should; password"`
		Labels      map[string]string `settingo:"Metadata labels; item_sep=';'; key_sep=:"`
	}

	s := settingo.NewSettings()
	s.Output = os.Stdout
	s.LookupEnv = func(key string) (string, bool) {
		switch key {
		case "APIKEY":
			return "tok_live_secret", true
		case "LABELS":
			return "env:prod;tier:edge", true
		}
		return "", false
	}
	s.Args = []string{"api-srv", "--port=9090"}

	cfg := &ServerConfig{
		Host:        "127.0.0.1",
		Port:        8080,
		ReadTimeout: 5 * time.Second,
	}

	if err := s.ParseToE(cfg, settingo.Verbose()); err != nil {
		panic(err)
	}
	fmt.Printf("host=%s port=%d timeout=%s env_label=%s\n",
		cfg.Host, cfg.Port, cfg.ReadTimeout, cfg.Labels["env"])

	// Output:
	// starting api-srv with vars:
	// 	-host: 127.0.0.1
	// 	-labels: map[env:prod tier:edge]
	// 	-port: 9090
	// 	-readtimeout: 5s
	// host=127.0.0.1 port=9090 timeout=5s env_label=prod
}

func ExampleNewSettings_programmatic() {
	s := settingo.NewSettings()
	s.LookupEnv = func(key string) (string, bool) {
		switch key {
		case "USERNAME":
			return "ALICE", true
		case "HOSTS":
			return "api.internal|db.internal", true
		}
		return "", false
	}
	s.Args = []string{"worker", "--workers=4", "-debug"}

	s.SetParsed("USERNAME", "guest", "Normalized username", strings.ToLower)
	s.SetInt("WORKERS", 2, "Worker concurrency", settingo.Options(1, 2, 4, 8))
	s.SetBool("DEBUG", false, "Enable debug logging")
	s.SetSlice("HOSTS", []string{"localhost"}, "Pipe-delimited hosts", "|")

	if err := s.ParseE(); err != nil {
		panic(err)
	}
	fmt.Printf("user=%s workers=%d debug=%t hosts=%v parsed=%t\n",
		s.Get("USERNAME"), s.GetInt("WORKERS"), s.GetBool("DEBUG"), s.GetSlice("HOSTS"), s.Parsed())

	// Output:
	// user=alice workers=4 debug=true hosts=[api.internal db.internal] parsed=true
}

func ExampleSettings_ParseE_validation() {
	s := settingo.NewSettings()
	s.LookupEnv = func(key string) (string, bool) {
		switch key {
		case "PORT":
			return "not-an-int", true
		case "TLS_ENABLED":
			return "yes", true
		}
		return "", false
	}
	s.Args = []string{"gateway", "--env=qa"}

	s.Set("API_TOKEN", "", "Upstream token", settingo.Should())
	s.SetInt("PORT", 8080, "Listen port")
	s.Set("ENV", "dev", "Environment", settingo.Options("dev", "staging", "prod"))
	s.SetBool("TLS_ENABLED", false, "Enable TLS")
	s.Set("TLS_CERT", "", "TLS certificate path", settingo.ShouldIf("TLS_ENABLED"))

	err := s.ParseE()
	fmt.Println(err)

	// Output:
	// flag: port invalid int "not-an-int" in environment variable PORT: strconv.Atoi: parsing "not-an-int": invalid syntax
	// flag: api_token Upstream token: should be set
	// flag: env qa: is not part of allowed options [dev staging prod]
	// flag: tls_cert must be set when [tls_enabled] are set
}

func ExampleEncrypt() {
	key, err := settingo.GenerateKey(32)
	if err != nil {
		panic(err)
	}
	payloadHex, err := settingo.Encrypt([]byte(key), "correct-horse-battery-staple")
	if err != nil {
		panic(err)
	}

	s := settingo.NewSettings()
	s.LookupEnv = func(k string) (string, bool) {
		if k == "DBPASS" {
			return payloadHex, true
		}
		return "", false
	}
	s.Args = []string{"billing-svc", "--dbpass", key}

	s.SetEncrypted("DBPASS", "", "Database password", settingo.Should())
	if err := s.ParseE(); err != nil {
		panic(err)
	}

	fmt.Println(s.MustGetEncrypted("DBPASS"))

	// Output:
	// correct-horse-battery-staple
}
