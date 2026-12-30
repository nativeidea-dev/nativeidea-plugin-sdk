package pluginapi

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Method names for nativeidea.database.v1.
const (
	// Provider-side methods (registered by database plugins such as nativeidea.database).
	MethodDatabaseRegisterSchemaProvider = "registerSchemaProvider"
	MethodDatabaseNotifySchemaChanged    = "notifySchemaChanged"

	// Consumer-side methods (invoked by ORM/framework plugins such as nativeidea.mybatisx).
	MethodDatabaseListDataSources        = "listDataSources"
	MethodDatabaseListTables             = "listTables"
	MethodDatabaseDescribeTable          = "describeTable"
	MethodDatabaseSubscribeSchemaChanges = "subscribeSchemaChanges"
)

// Multiplexed provider callback operations dispatched by the host on
// nativeidea.database.v1 registerSchemaProvider callbacks.
const (
	DatabaseProviderOpListDataSources = "list_data_sources"
	DatabaseProviderOpListTables      = "list_tables"
	DatabaseProviderOpDescribeTable   = "describe_table"
)

// Schema change event kinds broadcast via notifySchemaChanged and host lifecycle hooks.
const (
	DatabaseEventProviderRegistered      = "provider_registered"
	DatabaseEventProviderRemoved         = "provider_removed"
	DatabaseEventDataSourceConnected     = "datasource_connected"
	DatabaseEventDataSourceDisconnected  = "datasource_disconnected"
	DatabaseEventDataSourceRemoved       = "datasource_removed"
	DatabaseEventActiveDataSourceChanged = "active_datasource_changed"
	DatabaseEventSchemaUpdated           = "schema_updated"
	DatabaseEventTableDetailsLoaded      = "table_details_loaded"
)

// Relation kinds aligned with database table/view classifications.
const (
	DatabaseTableKindTable            = "table"
	DatabaseTableKindView             = "view"
	DatabaseTableKindMaterializedView = "materialized_view"
)

// --- Strictly Read-Only, Credential-Free Schema Wire Types ---

// DatabaseDataSourceInfo describes a configured data source's public, credential-free identity.
// Host-populated fields (ProviderID, ProviderPluginID) are stamped by the host broker and
// cannot be spoofed by providers. No credentials, usernames, hosts, ports, DSNs, SSH/TLS
// settings, or local OS file paths are exposed on this contract.
type DatabaseDataSourceInfo struct {
	ID               string `json:"id"`
	Name             string `json:"name"`
	Engine           string `json:"engine"`             // "postgres", "mysql", "sqlite", "redis", etc.
	IsSQL            bool   `json:"is_sql"`             // true for relational SQL engines
	Database         string `json:"database,omitempty"` // logical DB name (for file-based DBs, basename only — never full OS path)
	DefaultSchema    string `json:"default_schema,omitempty"`
	Connected        bool   `json:"connected"`
	ReadOnly         bool   `json:"read_only,omitempty"`
	IsActive         bool   `json:"is_active,omitempty"`          // true for the active/default project data source
	ColorTag         string `json:"color_tag,omitempty"`          // "", "prod", "staging", "dev", "local"
	ProviderID       string `json:"provider_id,omitempty"`        // stamped by host
	ProviderPluginID string `json:"provider_plugin_id,omitempty"` // stamped by host
}

// DatabaseSchemaSummary describes one schema/namespace inside a data source.
type DatabaseSchemaSummary struct {
	Name       string `json:"name"`
	IsDefault  bool   `json:"is_default,omitempty"`
	TableCount int    `json:"table_count,omitempty"`
}

// DatabaseColumnInfo describes one table or view column.
type DatabaseColumnInfo struct {
	Name          string `json:"name"`
	DataType      string `json:"data_type"`
	Nullable      bool   `json:"nullable"`
	DefaultExpr   string `json:"default_expr,omitempty"`
	HasDefault    bool   `json:"has_default,omitempty"`
	PrimaryKey    bool   `json:"primary_key,omitempty"`
	AutoIncrement bool   `json:"auto_increment,omitempty"`
	Comment       string `json:"comment,omitempty"`
	Ordinal       int    `json:"ordinal,omitempty"`
}

// DatabaseIndexInfo describes a table index.
type DatabaseIndexInfo struct {
	Name    string   `json:"name"`
	Columns []string `json:"columns"`
	Unique  bool     `json:"unique,omitempty"`
	Primary bool     `json:"primary,omitempty"`
	Type    string   `json:"type,omitempty"`
}

// DatabaseForeignKeyInfo describes a foreign key constraint.
type DatabaseForeignKeyInfo struct {
	Name       string   `json:"name"`
	Columns    []string `json:"columns"`
	RefSchema  string   `json:"ref_schema,omitempty"`
	RefTable   string   `json:"ref_table"`
	RefColumns []string `json:"ref_columns"`
	OnUpdate   string   `json:"on_update,omitempty"`
	OnDelete   string   `json:"on_delete,omitempty"`
}

// DatabaseTableSummary describes a table or view in a listTables response.
// Columns is populated only when IncludeColumns was requested and DetailsLoaded is true.
type DatabaseTableSummary struct {
	Schema        string               `json:"schema,omitempty"`
	Name          string               `json:"name"`
	Kind          string               `json:"kind"` // "table", "view", "materialized_view"
	Comment       string               `json:"comment,omitempty"`
	RowEstimate   int64                `json:"row_estimate,omitempty"`
	DetailsLoaded bool                 `json:"details_loaded,omitempty"`
	Columns       []DatabaseColumnInfo `json:"columns,omitempty"`
}

// DatabaseTableSchema carries complete introspected schema metadata for one table or view.
type DatabaseTableSchema struct {
	Schema        string                   `json:"schema,omitempty"`
	Name          string                   `json:"name"`
	Kind          string                   `json:"kind"`
	Comment       string                   `json:"comment,omitempty"`
	RowEstimate   int64                    `json:"row_estimate,omitempty"`
	DetailsLoaded bool                     `json:"details_loaded"`
	Columns       []DatabaseColumnInfo     `json:"columns,omitempty"`
	Indexes       []DatabaseIndexInfo      `json:"indexes,omitempty"`
	ForeignKeys   []DatabaseForeignKeyInfo `json:"foreign_keys,omitempty"`
}

// --- Provider Registration & Change Notification Payloads ---

// RegisterDatabaseSchemaProviderRequest registers one read-only schema provider.
// The returned Handle (BindHandle) atomically unregisters the provider on handle
// release or plugin deactivation and causes the host to emit DatabaseEventProviderRemoved.
type RegisterDatabaseSchemaProviderRequest struct {
	ID      string   `json:"id"`
	Engines []string `json:"engines,omitempty"`
}

// DatabaseSchemaProviderRequest is delivered by the host to a registered schema provider
// callback on the NSGo engine goroutine. Providers MUST return immediately from in-memory
// snapshots without blocking on network/DB I/O or holding locks across invoke_host.
type DatabaseSchemaProviderRequest struct {
	Op             string   `json:"op"` // "list_data_sources", "list_tables", "describe_table"
	DataSourceID   string   `json:"data_source_id,omitempty"`
	Schema         string   `json:"schema,omitempty"`
	Table          string   `json:"table,omitempty"`
	ConnectedOnly  bool     `json:"connected_only,omitempty"`
	SQLOnly        bool     `json:"sql_only,omitempty"`
	Engines        []string `json:"engines,omitempty"`
	IncludeViews   bool     `json:"include_views,omitempty"`
	IncludeColumns bool     `json:"include_columns,omitempty"`
	FetchIfMissing bool     `json:"fetch_if_missing,omitempty"`
}

// DatabaseSchemaProviderResponse is returned by a schema provider callback.
type DatabaseSchemaProviderResponse struct {
	DataSources   []DatabaseDataSourceInfo `json:"data_sources,omitempty"`
	DataSourceID  string                   `json:"data_source_id,omitempty"`
	Engine        string                   `json:"engine,omitempty"`
	DefaultSchema string                   `json:"default_schema,omitempty"`
	Schemas       []DatabaseSchemaSummary  `json:"schemas,omitempty"`
	Tables        []DatabaseTableSummary   `json:"tables,omitempty"`
	Found         bool                     `json:"found,omitempty"`
	DetailsLoaded bool                     `json:"details_loaded,omitempty"`
	Loading       bool                     `json:"loading,omitempty"`
	Table         *DatabaseTableSchema     `json:"table,omitempty"`
	Truncated     bool                     `json:"truncated,omitempty"`
}

// NotifyDatabaseSchemaChangedRequest is called by a registered provider to inform the host
// that data source connectivity or cached schema metadata changed.
type NotifyDatabaseSchemaChangedRequest struct {
	ProviderID   string `json:"provider_id"`
	Kind         string `json:"kind"` // DatabaseEvent*
	DataSourceID string `json:"data_source_id,omitempty"`
	Schema       string `json:"schema,omitempty"`
	Table        string `json:"table,omitempty"`
	Revision     uint64 `json:"revision,omitempty"`
}

// --- Consumer Query & Subscription Payloads ---

// ListDatabaseDataSourcesRequest filters visible data sources returned by listDataSources.
type ListDatabaseDataSourcesRequest struct {
	ConnectedOnly bool     `json:"connected_only,omitempty"`
	SQLOnly       bool     `json:"sql_only,omitempty"`
	Engines       []string `json:"engines,omitempty"`
}

// ListDatabaseDataSourcesResponse returns all visible data sources.
// Available is false (with empty DataSources and nil error) when no provider is registered
// or when the active workspace is untrusted (Restricted Mode).
type ListDatabaseDataSourcesResponse struct {
	Available   bool                     `json:"available"`
	DataSources []DatabaseDataSourceInfo `json:"data_sources,omitempty"`
}

// ListDatabaseTablesRequest queries cached schemas and tables from a data source.
type ListDatabaseTablesRequest struct {
	DataSourceID   string `json:"data_source_id,omitempty"` // empty -> active/default connected SQL data source
	Schema         string `json:"schema,omitempty"`         // empty -> all schemas in catalog
	IncludeViews   bool   `json:"include_views,omitempty"`
	IncludeColumns bool   `json:"include_columns,omitempty"` // include already-loaded columns only (no DB I/O)
}

// ListDatabaseTablesResponse returns cached schemas and tables for the resolved data source.
// Available is false when no provider is registered or the active workspace is untrusted.
type ListDatabaseTablesResponse struct {
	Available     bool                    `json:"available"`
	DataSourceID  string                  `json:"data_source_id,omitempty"`
	Engine        string                  `json:"engine,omitempty"`
	DefaultSchema string                  `json:"default_schema,omitempty"`
	Schemas       []DatabaseSchemaSummary `json:"schemas,omitempty"`
	Tables        []DatabaseTableSummary  `json:"tables,omitempty"`
	Truncated     bool                    `json:"truncated,omitempty"`
}

// DescribeDatabaseTableRequest queries full column, index, and foreign-key metadata for one table or view.
type DescribeDatabaseTableRequest struct {
	DataSourceID   string `json:"data_source_id,omitempty"` // empty -> active/default connected SQL data source
	Schema         string `json:"schema,omitempty"`         // empty -> default schema fallback
	Table          string `json:"table"`
	FetchIfMissing bool   `json:"fetch_if_missing,omitempty"` // if true & DS already connected, trigger async background introspection
}

// DescribeDatabaseTableResponse returns full table metadata if cached.
// When DetailsLoaded is false and Loading is true, the provider has queued an async
// background introspection and will emit DatabaseEventTableDetailsLoaded upon completion.
// Available is false when no provider is registered or the active workspace is untrusted.
type DescribeDatabaseTableResponse struct {
	Available     bool                 `json:"available"`
	Found         bool                 `json:"found"`
	DetailsLoaded bool                 `json:"details_loaded"`
	Loading       bool                 `json:"loading,omitempty"`
	DataSourceID  string               `json:"data_source_id,omitempty"`
	Engine        string               `json:"engine,omitempty"`
	Table         *DatabaseTableSchema `json:"table,omitempty"`
}

// SubscribeDatabaseSchemaChangesRequest subscribes a consumer callback to schema change events.
type SubscribeDatabaseSchemaChangesRequest struct {
	DataSourceIDs []string `json:"data_source_ids,omitempty"` // empty -> all
	Kinds         []string `json:"kinds,omitempty"`           // empty -> all
}

// DatabaseSchemaChangeEvent is delivered asynchronously to subscribers when provider
// registration, data source connectivity, or cached schema metadata changes.
type DatabaseSchemaChangeEvent struct {
	ProviderID       string `json:"provider_id,omitempty"`
	ProviderPluginID string `json:"provider_plugin_id,omitempty"`
	Kind             string `json:"kind"`
	DataSourceID     string `json:"data_source_id,omitempty"`
	Schema           string `json:"schema,omitempty"`
	Table            string `json:"table,omitempty"`
	Revision         uint64 `json:"revision,omitempty"`
}

func validateDatabaseIdentifier(field, value string, required bool) error {
	if strings.ContainsRune(value, 0) {
		return fmt.Errorf("pluginapi: %s contains NUL byte", field)
	}
	if required && strings.TrimSpace(value) == "" {
		return fmt.Errorf("pluginapi: %s is required", field)
	}
	return nil
}

func validateDatabaseIdentifierSlice(field string, values []string) error {
	for _, v := range values {
		if strings.ContainsRune(v, 0) {
			return fmt.Errorf("pluginapi: %s contains NUL byte", field)
		}
	}
	return nil
}

// --- Typed Client SDK Methods for nativeidea.database.v1 ---

// RegisterDatabaseSchemaProvider registers a read-only database schema provider on
// nativeidea.database.v1. The returned Handle automatically unregisters the provider
// and detaches its callback when released or when the plugin deactivates.
func (c *Client) RegisterDatabaseSchemaProvider(
	req RegisterDatabaseSchemaProviderRequest,
	handler func(DatabaseSchemaProviderRequest) (DatabaseSchemaProviderResponse, error),
) (Handle, error) {
	if err := validateDatabaseIdentifier("provider id", req.ID, true); err != nil {
		return 0, err
	}
	if err := validateDatabaseIdentifierSlice("engines", req.Engines); err != nil {
		return 0, err
	}
	if handler == nil {
		return 0, fmt.Errorf("pluginapi: database schema provider handler is required")
	}
	cb := func(input []byte) ([]byte, error) {
		var ev DatabaseSchemaProviderRequest
		if len(input) > 0 {
			if err := json.Unmarshal(input, &ev); err != nil {
				return nil, err
			}
		}
		res, err := handler(ev)
		if err != nil {
			return nil, err
		}
		return json.Marshal(res)
	}
	return c.callJSON(ServiceDatabase, MethodDatabaseRegisterSchemaProvider, req, cb, nil)
}

// NotifyDatabaseSchemaChanged informs the host broker that a registered provider's
// data source connectivity or cached schema metadata changed.
func (c *Client) NotifyDatabaseSchemaChanged(req NotifyDatabaseSchemaChangedRequest) error {
	if err := validateDatabaseIdentifier("provider_id", req.ProviderID, true); err != nil {
		return err
	}
	if err := validateDatabaseIdentifier("kind", req.Kind, true); err != nil {
		return err
	}
	if err := validateDatabaseIdentifier("data_source_id", req.DataSourceID, false); err != nil {
		return err
	}
	if err := validateDatabaseIdentifier("schema", req.Schema, false); err != nil {
		return err
	}
	if err := validateDatabaseIdentifier("table", req.Table, false); err != nil {
		return err
	}
	_, err := c.callJSON(ServiceDatabase, MethodDatabaseNotifySchemaChanged, req, nil, nil)
	return err
}

// ListDatabaseDataSources queries visible, credential-free data source metadata from
// registered database schema providers. Returns Available: false when no provider is
// registered or the active workspace is untrusted (Restricted Mode).
func (c *Client) ListDatabaseDataSources(req ListDatabaseDataSourcesRequest) (ListDatabaseDataSourcesResponse, error) {
	if err := validateDatabaseIdentifierSlice("engines", req.Engines); err != nil {
		return ListDatabaseDataSourcesResponse{}, err
	}
	var resp ListDatabaseDataSourcesResponse
	_, err := c.callJSON(ServiceDatabase, MethodDatabaseListDataSources, req, nil, &resp)
	return resp, err
}

// ListDatabaseTables queries cached schemas and tables from a data source.
// Returns Available: false when no provider is registered or the active workspace is untrusted.
func (c *Client) ListDatabaseTables(req ListDatabaseTablesRequest) (ListDatabaseTablesResponse, error) {
	if err := validateDatabaseIdentifier("data_source_id", req.DataSourceID, false); err != nil {
		return ListDatabaseTablesResponse{}, err
	}
	if err := validateDatabaseIdentifier("schema", req.Schema, false); err != nil {
		return ListDatabaseTablesResponse{}, err
	}
	var resp ListDatabaseTablesResponse
	_, err := c.callJSON(ServiceDatabase, MethodDatabaseListTables, req, nil, &resp)
	return resp, err
}

// DescribeDatabaseTable queries full column, index, and foreign-key metadata for one
// table or view. Returns Available: false when no provider is registered or the active
// workspace is untrusted.
func (c *Client) DescribeDatabaseTable(req DescribeDatabaseTableRequest) (DescribeDatabaseTableResponse, error) {
	if err := validateDatabaseIdentifier("data_source_id", req.DataSourceID, false); err != nil {
		return DescribeDatabaseTableResponse{}, err
	}
	if err := validateDatabaseIdentifier("schema", req.Schema, false); err != nil {
		return DescribeDatabaseTableResponse{}, err
	}
	if err := validateDatabaseIdentifier("table", req.Table, true); err != nil {
		return DescribeDatabaseTableResponse{}, err
	}
	var resp DescribeDatabaseTableResponse
	_, err := c.callJSON(ServiceDatabase, MethodDatabaseDescribeTable, req, nil, &resp)
	return resp, err
}

// SubscribeDatabaseSchemaChanges subscribes a consumer callback to asynchronous
// database schema change events. The returned Handle automatically detaches the
// subscription and its callback when released or when the plugin deactivates.
func (c *Client) SubscribeDatabaseSchemaChanges(
	req SubscribeDatabaseSchemaChangesRequest,
	onEvent func(DatabaseSchemaChangeEvent) error,
) (Handle, error) {
	if err := validateDatabaseIdentifierSlice("data_source_ids", req.DataSourceIDs); err != nil {
		return 0, err
	}
	if err := validateDatabaseIdentifierSlice("kinds", req.Kinds); err != nil {
		return 0, err
	}
	if onEvent == nil {
		return 0, fmt.Errorf("pluginapi: database schema change callback is required")
	}
	cb := func(input []byte) ([]byte, error) {
		var ev DatabaseSchemaChangeEvent
		if len(input) > 0 {
			if err := json.Unmarshal(input, &ev); err != nil {
				return nil, err
			}
		}
		return nil, onEvent(ev)
	}
	return c.callJSON(ServiceDatabase, MethodDatabaseSubscribeSchemaChanges, req, cb, nil)
}
