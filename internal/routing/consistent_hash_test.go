package routing

import (
	"fmt"
	"testing"

	pb "klepec/proto"
)

// Ustvari testno inferenčno vozlišče.
func createNode(id string) *pb.NodeInfo {
	return &pb.NodeInfo{
		NodeId:  id,
		Address: "localhost:5001",
		Type:    pb.NodeType_NODE_TYPE_INFERENCE,
	}
}

// Test enakomerne razporeditve uporabnikov.
func TestConsistentHashDistribution(t *testing.T) {
	nodes := []*pb.NodeInfo{
		createNode("inference-1"),
		createNode("inference-2"),
	}

	hashRing := NewConsistentHash(nodes)

	counts := make(map[string]int)

	const numberOfUsers = 10000

	for userID := int64(1); userID <= numberOfUsers; userID++ {
		node := hashRing.GetNode(userID)

		if node == nil {
			t.Fatal("GetNode je vrnil nil")
		}

		counts[node.NodeId]++
	}

	for _, node := range nodes {
		percentage := float64(counts[node.NodeId]) /
			float64(numberOfUsers) * 100

		t.Logf(
			"Vozlišče %s je dobilo %d uporabnikov (%.2f%%)",
			node.NodeId,
			counts[node.NodeId],
			percentage,
		)

		// Dovolimo odstopanje zaradi hash razporeditve.
		if percentage < 35 || percentage > 65 {
			t.Errorf(
				"razporeditev ni dovolj enakomerna: %.2f%% za %s",
				percentage,
				node.NodeId,
			)
		}
	}
}

// Test stabilnosti ob dodajanju novega vozlišča.
func TestConsistentHashStability(t *testing.T) {
	oldNodes := []*pb.NodeInfo{
		createNode("inference-1"),
		createNode("inference-2"),
	}

	newNodes := []*pb.NodeInfo{
		createNode("inference-1"),
		createNode("inference-2"),
		createNode("inference-3"),
	}

	oldRing := NewConsistentHash(oldNodes)
	newRing := NewConsistentHash(newNodes)

	const numberOfUsers = 10000

	movedUsers := 0

	for userID := int64(1); userID <= numberOfUsers; userID++ {
		oldNode := oldRing.GetNode(userID)
		newNode := newRing.GetNode(userID)

		if oldNode.NodeId != newNode.NodeId {
			movedUsers++
		}
	}

	percentage := float64(movedUsers) /
		float64(numberOfUsers) * 100

	t.Logf(
		"Po dodajanju tretjega vozlišča se je premaknilo %d uporabnikov (%.2f%%)",
		movedUsers,
		percentage,
	)

	// Pri dodajanju tretjega enakovrednega vozlišča
	// pričakujemo približno tretjino prerazporejenih uporabnikov.
	if percentage < 20 || percentage > 45 {
		t.Errorf(
			"nepričakovan delež premaknjenih uporabnikov: %.2f%%",
			percentage,
		)
	}
}

// Test, da je izbira vozlišča deterministična.
func TestConsistentHashDeterministic(t *testing.T) {
	nodes := []*pb.NodeInfo{
		createNode("inference-1"),
		createNode("inference-2"),
	}

	firstRing := NewConsistentHash(nodes)
	secondRing := NewConsistentHash(nodes)

	for userID := int64(1); userID <= 1000; userID++ {
		first := firstRing.GetNode(userID)
		second := secondRing.GetNode(userID)

		if first.NodeId != second.NodeId {
			t.Errorf(
				"uporabnik %d je dobil različni vozlišči",
				userID,
			)
		}
	}

	fmt.Println("Determinističnost uspešno preverjena")
}
