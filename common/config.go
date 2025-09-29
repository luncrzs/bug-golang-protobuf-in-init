package common

import (
	"embed"
	"log"

	"google.golang.org/protobuf/proto"
)

//go:embed config.proto.data
var dataFiles embed.FS

var ResultMap map[string]*ResultItem

func init() {
	var configData ConfigData
	bytes, err := dataFiles.ReadFile("config.proto.data")
	if err != nil {
		log.Fatalln("ReadFile", err)
	}
	err = proto.Unmarshal(bytes, &configData)
	if err != nil {
		log.Fatalln("proto.Unmarshal", err)
	}
	ResultMap = configData.ResultMap
}
