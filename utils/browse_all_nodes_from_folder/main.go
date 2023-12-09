package main

import (
	"context"
	"encoding/csv"
	"github.com/gopcua/opcua"
	"github.com/gopcua/opcua/errors"
	"github.com/gopcua/opcua/id"
	"github.com/gopcua/opcua/ua"
	"log"
	"os"
	"strconv"
	clientCloser "utils/close_client"
	"utils/get_all_folders"
	clientMaker "utils/make_client"
)

type NodeDef struct {
	NodeID      *ua.NodeID
	NodeClass   ua.NodeClass
	BrowseName  string
	Description string
	AccessLevel ua.AccessLevelType
	Path        string
	DataType    string
	Writable    bool
	Unit        string
	Scale       string
	Min         string
	Max         string
}

func (n NodeDef) Records() []string {
	return []string{n.BrowseName, n.DataType, n.NodeID.String(), n.Unit, n.Scale, n.Min, n.Max, strconv.FormatBool(n.Writable), n.Description}
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	return a + "." + b
}

func browse(ctx context.Context, n *opcua.Node, path string, level int) ([]NodeDef, error) {
	if level > 10 {
		return nil, nil
	}

	attrs, err := n.Attributes(ctx, ua.AttributeIDNodeClass, ua.AttributeIDBrowseName, ua.AttributeIDDescription, ua.AttributeIDAccessLevel, ua.AttributeIDDataType)
	if err != nil {
		return nil, err
	}

	var def = NodeDef{
		NodeID: n.ID,
	}

	switch err := attrs[0].Status; {
	case errors.Is(err, ua.StatusOK):
		def.NodeClass = ua.NodeClass(attrs[0].Value.Int())
	default:
		return nil, err
	}

	switch err := attrs[1].Status; {
	case errors.Is(err, ua.StatusOK):
		def.BrowseName = attrs[1].Value.String()
	default:
		return nil, err
	}

	switch err := attrs[2].Status; {
	case errors.Is(err, ua.StatusOK):
		def.Description = attrs[2].Value.String()
	case errors.Is(err, ua.StatusBadAttributeIDInvalid):
	default:
		return nil, err
	}

	switch err := attrs[3].Status; {
	case errors.Is(err, ua.StatusOK):
		def.AccessLevel = ua.AccessLevelType(attrs[3].Value.Int())
		def.Writable = def.AccessLevel&ua.AccessLevelTypeCurrentWrite == ua.AccessLevelTypeCurrentWrite
	case errors.Is(err, ua.StatusBadAttributeIDInvalid):
	default:
		return nil, err
	}

	switch err := attrs[4].Status; {
	case errors.Is(err, ua.StatusOK):
		switch v := attrs[4].Value.NodeID().IntID(); v {
		case id.DateTime:
			def.DataType = "time.Time"
		case id.Boolean:
			def.DataType = "bool"
		case id.SByte:
			def.DataType = "int8"
		case id.Int16:
			def.DataType = "int16"
		case id.Int32:
			def.DataType = "int32"
		case id.Byte:
			def.DataType = "byte"
		case id.UInt16:
			def.DataType = "uint16"
		case id.UInt32:
			def.DataType = "uint32"
		case id.UtcTime:
			def.DataType = "time.Time"
		case id.String:
			def.DataType = "string"
		case id.Float:
			def.DataType = "float32"
		case id.Double:
			def.DataType = "float64"
		default:
			def.DataType = attrs[4].Value.NodeID().String()
		}
	case errors.Is(err, ua.StatusBadAttributeIDInvalid):
	default:
		return nil, err
	}

	def.Path = join(path, def.BrowseName)

	var nodes []NodeDef
	if def.NodeClass == ua.NodeClassVariable {
		nodes = append(nodes, def)
	}

	browseChildren := func(refType uint32) error {
		refs, err := n.ReferencedNodes(ctx, refType, ua.BrowseDirectionForward, ua.NodeClassAll, true)
		if err != nil {
			return errors.Errorf("References: %d: %s", refType, err)
		}
		for _, rn := range refs {
			children, err := browse(ctx, rn, def.Path, level+1)
			if err != nil {
				return errors.Errorf("browse children: %s", err)
			}
			nodes = append(nodes, children...)
		}
		return nil
	}

	if err := browseChildren(id.HasComponent); err != nil {
		return nil, err
	}
	if err := browseChildren(id.Organizes); err != nil {
		return nil, err
	}
	if err := browseChildren(id.HasProperty); err != nil {
		return nil, err
	}
	return nodes, nil
}

func BrowseAllNodesFromHandler(client *opcua.Client, nodeID string) {

	ctx := context.Background()

	parseNodeID, err := ua.ParseNodeID(nodeID)
	if err != nil {
		log.Fatalf("invalid node parseNodeID: %s", err)
	}

	nodeList, err := browse(ctx, client.Node(parseNodeID), "", 0)
	if err != nil {
		log.Fatal(err)
	}

	w := csv.NewWriter(os.Stdout)
	w.Comma = ';'
	hdr := []string{"Name", "Type", "Addr", "Unit (SI)", "Scale", "Min", "Max", "Writable", "Description"}
	err = w.Write(hdr)
	if err != nil {
		return
	}
	for _, s := range nodeList {
		err := w.Write(s.Records())
		if err != nil {
			return
		}
	}
	w.Flush()
}

func main() {
	// Пример использования функции
	client, err := clientMaker.GetClient("localhost:49875")
	if err != nil {
		log.Fatal(err)
	}
	needNodeDisplayName := "Для симуляции"
	nodeID, nodeClass, displayName, err := get_all_folders.GetAllFoldersFromServer(client, needNodeDisplayName)
	if err != nil {
		log.Fatal(err)
	}
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("NodeID: %v, NodeClass: %v, DisplayName: %s\n", nodeID, nodeClass, displayName)
	err = clientCloser.CloseClient(client)
}
