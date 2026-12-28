package snowflake

import (
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync"

	snowflake "github.com/bwmarrin/snowflake"
)

var (
	currentNode *snowflake.Node
	nodeOnce    sync.Once
)

func init() {
	snowflake.Epoch = 1577836800000 // 2020-01-01 00:00:00 UTC
	snowflake.NodeBits = 8
	snowflake.StepBits = 14
}

func GenerateID() snowflake.ID {
	node := getNode()
	id := node.Generate()

	return id
}

func GenerateInt64() int64 {
	id := GenerateID()
	// slog.Debug("generated id", "id", id)
	return id.Int64()
}

func GenerateBase36() string {
	s36 := strconv.FormatInt(GenerateInt64(), 36)
	return s36
}

// getNode creates the node on first use. It is safe for concurrent callers.
func getNode() *snowflake.Node {
	nodeOnce.Do(func() {
		nodeId := getNodeId()
		node, err := snowflake.NewNode(nodeId)
		if err != nil {
			slog.Error("failed to create node", "node_id", nodeId, "error", err)
			os.Exit(1)
		}
		slog.Info("creating new node", "node_id", nodeId)
		currentNode = node
	})
	return currentNode
}

// node id is a uniq number from 0 to 255
// it is set by the env variable HOSTNAME
// the HOSTNAME is automatically set by k8s statefulset
func getNodeId() int64 {
	hostName := os.Getenv("HOSTNAME")
	if hostName == "" {
		return 0
	}

	podIndex, _ := strings.CutPrefix(hostName, "snowflake-id-gen-")
	intIndex, err := strconv.Atoi(podIndex)

	if err != nil {
		return 0
	}
	return int64(intIndex)
}
