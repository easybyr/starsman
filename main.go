package main

import (
	"flag"
	"fmt"
	"os"
	"starsman/util"
)


var m = flag.String("m", "", "微服务名称参数")


func main() {
	flag.Parse()
	var serviceName = *m
	if serviceName == "" {
		fmt.Println("缺少微服务名称参数，请添加命令行参数: -m {微服务名称}")
		os.Exit(1)
	}
	fmt.Printf("start to create stars microservice: %s\n", serviceName)

	sourcemoduleName := "stars-sample"
	modifications := map[string] string {
		"sample": serviceName,
	}

	var ignoreDirs []string = []string {"public", "example"} 

	var starsModuleName string = fmt.Sprintf("stars-%s", serviceName)
	if util.IsDirExists(starsModuleName) {
		fmt.Printf("微服务[%s] 已存在！", starsModuleName)
		os.Exit(2)
	}

	
	util.CopyDir(sourcemoduleName, starsModuleName, modifications, ignoreDirs)

	fmt.Printf("create stars microservice: %s successfully!", starsModuleName)
}


