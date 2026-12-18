package routing

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"sort"

	pb "klepec/proto"
)

const virtualNodes = 100

type hashPoint struct {
	hash uint64
	node *pb.NodeInfo
}

type ConsistentHash struct {
	ring []hashPoint
}

func NewConsistentHash(nodes []*pb.NodeInfo) *ConsistentHash {
	ring := make([]hashPoint, 0, len(nodes)*virtualNodes)

	for _, node := range nodes {
		for i := 0; i < virtualNodes; i++ {
			key := fmt.Sprintf("%s#%d", node.NodeId, i)

			ring = append(ring, hashPoint{
				hash: hashString(key),
				node: node,
			})
		}
	}

	sort.Slice(ring, func(i, j int) bool {
		if ring[i].hash == ring[j].hash {
			return ring[i].node.NodeId < ring[j].node.NodeId
		}
		return ring[i].hash < ring[j].hash
	})

	return &ConsistentHash{
		ring: ring,
	}
}

func (ch *ConsistentHash) GetNode(userID int64) *pb.NodeInfo {
	if len(ch.ring) == 0 {
		return nil
	}

	userHash := hashString(fmt.Sprintf("user:%d", userID))

	index := sort.Search(len(ch.ring), func(i int) bool {
		return ch.ring[i].hash >= userHash
	})

	if index == len(ch.ring) {
		index = 0
	}

	return ch.ring[index].node
}

func hashString(value string) uint64 {
	sum := sha256.Sum256([]byte(value))
	return binary.BigEndian.Uint64(sum[:8])
}
