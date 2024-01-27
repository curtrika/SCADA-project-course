package service

import (
	"context"
	"github.com/AlexandrLevkovets/opcua"
	"github.com/AlexandrLevkovets/opcua/errors"
	"github.com/AlexandrLevkovets/opcua/id"
	"github.com/AlexandrLevkovets/opcua/ua"
	"refactor_publisher/internal/models"
	"strings"
)

//
//func join(a, b string) string {
//	if a == "" {
//		return b
//	}
//	strings.jo
//	return a + "." + b
//}

func GetMainNodeID(client *opcua.Client, cfg models.Config) (*ua.NodeID, error) {
	nodeID, err := getAllFoldersFromServer(client, cfg.NeedNodeDisplayName)
	if err != nil {
		return nil, err
	}
	return nodeID.NodeID, nil
}

func BrowseAllNodesFromHandler(client *opcua.Client, nodeID *ua.NodeID) ([]models.NodeDef, error) {
	ctx := context.Background()
	parseNodeID, err := ua.ParseNodeID(nodeID.String())
	if err != nil {
		return nil, err
	}

	nodeList, err := browse(ctx, client.Node(parseNodeID), "", 0)
	if err != nil {
		return nil, err
	}

	return nodeList, nil
}

func browse(ctx context.Context, n *opcua.Node, path string, level int) ([]models.NodeDef, error) {
	if level > 10 {
		return nil, nil
	}

	attrs, err := n.Attributes(ctx, ua.AttributeIDNodeClass, ua.AttributeIDBrowseName, ua.AttributeIDDescription, ua.AttributeIDAccessLevel, ua.AttributeIDDataType)
	if err != nil {
		return nil, err
	}

	var def = models.NodeDef{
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

	def.Path = strings.Join([]string{path, def.BrowseName}, ".")
	//def.Path = join(path, def.BrowseName)

	var nodes []models.NodeDef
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
