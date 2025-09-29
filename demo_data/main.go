package main

import (
	"log"
	"os"

	"example.com/bug/protobuf-in-init/common"
	"google.golang.org/protobuf/proto"
)

func main() {
	configData := common.ConfigData{
		ResultMap: map[string]*common.ResultItem{
			"0": {
				Number: 0,
				List:   make([]*common.ResultRow, 0, 400),
			},
		},
	}
	for i := range 400 {
		configData.ResultMap["0"].List = append(configData.ResultMap["0"].List, &common.ResultRow{
			Items: []int32{int32(i), int32(i + 1), int32(i + 2)},
		})
	}
	bytes, err := proto.Marshal(&configData)
	if err != nil {
		log.Fatalln("proto.Marshal", err)
	}
	err = os.WriteFile("common/config.proto.data", bytes, 0644)
	if err != nil {
		log.Fatalln("WriteFile", err)
	}
}
