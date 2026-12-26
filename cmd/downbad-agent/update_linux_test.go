package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestUserUpdateCron(t *testing.T) {
	original := []byte("# team jobs\n*/2 * * * * example\n")
	enabled := updateCron(original, true)
	if !bytes.Equal(enabled, updateCron(enabled, true)) || !bytes.Equal(original, updateCron(enabled, false)) || bytes.Count(enabled, []byte(cronMarker)) != 1 {
		t.Fatal("non-idempotent user scheduler")
	}
}

func TestSupportedAgentContainer(t *testing.T) {
	const fixture = `{"Name":"/overline-agent","Config":{"User":"65534:65534","Entrypoint":["/overline-agent"],"Env":["OVERLINE_DISK_PATH=/disk"]},"HostConfig":{"NetworkMode":"host","ReadonlyRootfs":true,"CapDrop":["ALL"],"RestartPolicy":{"Name":"unless-stopped"}},"Mounts":[{"Type":"bind","Destination":"/disk","Source":"/home/demo/.overline-disk"},{"Type":"bind","Destination":"/overline","Source":"/home/demo/.overline/services"}]}`
	for _, pair := range [][2]string{{"", ""}, {"65534:65534", "root"}, {"ALL", "SYS_ADMIN"}, {"true", "false"}, {".overline-disk", "private"}, {"/overline-agent", "/unrelated"}, {`"Type":"bind"`, `"RW":true,"Type":"bind"`}} {
		var c agentContainerInfo
		if err := json.Unmarshal([]byte(strings.Replace(fixture, pair[0], pair[1], 1)), &c); err != nil {
			t.Fatal(err)
		}
		if c.supported("/home/demo") != (pair[0] == "") {
			t.Error("profile misclassified", pair)
		}
	}
	t.Setenv("DOCKER_CONTEXT", "")
	t.Setenv("DOCKER_HOST", "tcp://example.invalid:1234")
	if configureDocker(&updateHost{}, "/home/demo") == nil {
		t.Fatal("accepted remote daemon")
	}
}
