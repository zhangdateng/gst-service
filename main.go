package main

import (
	"log"

	"gusantong/router"
	"gusantong/version"

	"git.100tal.com/tal_content_arch_lib/pontos"
)

func main() {
	if err := pontos.InitApp(pontos.WithAppVersion(version.TAG)); err != nil {
		panic(err)
	}

	// register router
	router.RegisterRouter(pontos.Server.GinEngine())

	err := pontos.Server.ListenAndServe()
	if err != nil {
		log.Fatalf("Server stop err:%v\n", err)
	} else {
		log.Println("Server exit")
	}
}
