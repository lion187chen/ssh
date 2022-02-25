package main

import (
	"gitee.com/yuzhen-iot-team/ssh"
)

func main() {

	client, err := ssh.NewClient("localhost", "22", "root", "ubuntu")
	if err != nil {
		panic(err)
	}
	defer client.Close()
	var remotedir = "/root/test/"
	// upload dir
	var local = "/home/ubuntu/go/src/gitee.com/yuzhen-iot-team/ssh/test/upload/"
	client.Upload(local, remotedir)
	// upload file
	local = "/home/ubuntu/go/src/gitee.com/yuzhen-iot-team/ssh/test/upload/file"
	client.Upload(local, remotedir)

}
