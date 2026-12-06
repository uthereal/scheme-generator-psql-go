package parser

import (
	"github.com/pganalyze/pg_query_go/v6"
)

// pgCatalogSchema is PostgreSQL's built-in catalog schema name.
const pgCatalogSchema = "pg_catalog"

// pgQueryNodeToString extracts the string value from a PostgreSQL node.
func pgQueryNodeToString(node *pg_query.Node) string {
	if node == nil {
		return ""
	}
	str, ok := node.Node.(*pg_query.Node_String_)
	if !ok || str.String_ == nil {
		return ""
	}

	return str.String_.Sval
}

// pgQueryObjectToString extracts a single string identifier or list item.
func pgQueryObjectToString(obj *pg_query.Node) string {
	names := pgQueryObjectToStrings(obj)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

// pgQueryObjectToStrings extracts string identifiers from an object node.
func pgQueryObjectToStrings(objNode *pg_query.Node) []string {
	if objNode == nil {
		return nil
	}

	switch n := objNode.Node.(type) {
	case *pg_query.Node_List:
		if n.List == nil {
			return nil
		}
		names := make([]string, 0, len(n.List.Items))
		for _, item := range n.List.Items {
			if item == nil {
				continue
			}
			names = append(names, pgQueryNodeToString(item))
		}
		return names

	case *pg_query.Node_String_:
		if n.String_ == nil {
			return nil
		}
		return []string{n.String_.Sval}

	case *pg_query.Node_TypeName:
		if n.TypeName == nil {
			return nil
		}
		names := make([]string, 0, len(n.TypeName.Names))
		for _, item := range n.TypeName.Names {
			if item == nil {
				continue
			}
			names = append(names, pgQueryNodeToString(item))
		}
		return names

	default:
		return nil
	}
}

// extractTypeSchemaAndName returns the explicit schema (if non-catalog) and
// data type name from a TypeName node.
func extractTypeSchemaAndName(typeName *pg_query.TypeName) (string, string) {
	names := typeName.Names
	if len(names) == 0 {
		return "", ""
	}

	name := pgQueryNodeToString(names[len(names)-1])
	if len(names) < 2 {
		return "", name
	}

	schema := pgQueryNodeToString(names[len(names)-2])
	if schema == pgCatalogSchema {
		return "", name
	}

	return schema, name
}

// splitSchemaAndName splits qualified identifier parts into a schema name
// (defaulting to defaultSchemaName) and an object name.
func splitSchemaAndName(names []string) (string, string) {
	switch {
	case len(names) == 1:
		return defaultSchemaName, names[0]
	case len(names) > 1:
		return names[len(names)-2], names[len(names)-1]
	default:
		return defaultSchemaName, ""
	}
}

// extractSchemaAndName extracts schema and object names from AST string nodes.
func extractSchemaAndName(names []*pg_query.Node) (string, string) {
	parts := make([]string, 0, len(names))
	for _, n := range names {
		if n != nil {
			parts = append(parts, pgQueryNodeToString(n))
		}
	}
	return splitSchemaAndName(parts)
}
