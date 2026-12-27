package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"os"

	"jhol.dev/internal/middleware"
	"jhol.dev/internal/server"
)

//go:embed all:dist
var distFS embed.FS

func main() {
	port := flag.Int("port", 8123, "server port")
	contentDir := flag.String("content", "content", "content directory path")
	dataDir := flag.String("data", "data", "data directory for likes, etc.")
	dev := flag.Bool("dev", false, "enable dev mode (proxy to Vite)")
	adminToken := flag.String("admin-token", "", "admin token for /api/admin/stats (default: $ADMIN_TOKEN)")
	proxies := flag.String("trusted-proxies", os.Getenv("TRUSTED_PROXIES"), "comma-separated addresses or CIDRs of reverse proxies that set X-Real-IP, besides loopback")
	flag.Parse()
	if *adminToken == "" {
		*adminToken = os.Getenv("ADMIN_TOKEN")
	}

	if err := middleware.TrustProxies(*proxies); err != nil {
		log.Fatal(err)
	}

	var frontendFS fs.FS
	if !*dev {
		var err error
		frontendFS, err = fs.Sub(distFS, "dist")
		if err != nil {
			log.Fatal("failed to get dist sub-filesystem:", err)
		}
	}

	if err := server.Run(server.Config{
		Port:       *port,
		ContentDir: *contentDir,
		DataDir:    *dataDir,
		DevMode:    *dev,
		FrontendFS: frontendFS,
		AdminToken: *adminToken,
	}); err != nil {
		log.Fatal(err)
	}
}
