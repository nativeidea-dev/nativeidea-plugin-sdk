package pluginapi

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// databaseHandleCaller is a thread-safe test ServiceCaller that mimics host
// BindHandle ownership and callback cleanup when a Handle is released/closed.
type databaseHandleCaller struct {
	mu      sync.Mutex
	calls   []recordedCall
	respMap map[string][]byte
	errMap  map[string]error
	nextH   Handle
	bound   map[Handle]CallbackHandler
}

func newDatabaseHandleCaller() *databaseHandleCaller {
	return &databaseHandleCaller{
		respMap: make(map[string][]byte),
		errMap:  make(map[string]error),
		bound:   make(map[Handle]CallbackHandler),
	}
}

func (d *databaseHandleCaller) InvokeHost(service, method string, payload []byte, cb CallbackHandler) (Handle, []byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	key := service + "." + method
	d.calls = append(d.calls, recordedCall{
		service: service,
		method:  method,
		payload: append([]byte(nil), payload...),
		cb:      cb,
	})
	if err := d.errMap[key]; err != nil {
		return 0, nil, err
	}
	d.nextH++
	h := d.nextH
	if cb != nil {
		d.bound[h] = cb
	}
	var out []byte
	if resp, ok := d.respMap[key]; ok {
		out = append([]byte(nil), resp...)
	}
	return h, out, nil
}

func (d *databaseHandleCaller) dispatch(h Handle, input []byte) ([]byte, error) {
	d.mu.Lock()
	cb := d.bound[h]
	d.mu.Unlock()
	if cb == nil {
		return nil, errors.New("handle closed")
	}
	return cb(input)
}

func (d *databaseHandleCaller) closeHandle(h Handle) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.bound[h]; !ok {
		return false
	}
	delete(d.bound, h)
	return true
}

func (d *databaseHandleCaller) activeHandles() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.bound)
}

func (d *databaseHandleCaller) callCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.calls)
}

func TestDatabaseV1JSONRoundTripAndOmitEmpty(t *testing.T) {
	ds := DatabaseDataSourceInfo{
		ID:               "ds-pg-1",
		Name:             "Orders Primary",
		Engine:           "postgres",
		IsSQL:            true,
		Database:         "orders",
		DefaultSchema:    "public",
		Connected:        true,
		ReadOnly:         true,
		IsActive:         true,
		ColorTag:         "prod",
		ProviderID:       "nativeidea.database.schema",
		ProviderPluginID: "nativeidea.database",
	}
	dsRaw, err := json.Marshal(ds)
	if err != nil {
		t.Fatalf("marshal DatabaseDataSourceInfo: %v", err)
	}
	var dsDecoded DatabaseDataSourceInfo
	if err := json.Unmarshal(dsRaw, &dsDecoded); err != nil {
		t.Fatalf("unmarshal DatabaseDataSourceInfo: %v", err)
	}
	if dsDecoded != ds {
		t.Fatalf("DatabaseDataSourceInfo round-trip mismatch: got %+v want %+v", dsDecoded, ds)
	}

	minDSRaw, err := json.Marshal(DatabaseDataSourceInfo{
		ID:        "ds-redis",
		Name:      "Cache",
		Engine:    "redis",
		IsSQL:     false,
		Connected: false,
	})
	if err != nil {
		t.Fatalf("marshal minimal DatabaseDataSourceInfo: %v", err)
	}
	if string(minDSRaw) != `{"id":"ds-redis","name":"Cache","engine":"redis","is_sql":false,"connected":false}` {
		t.Fatalf("unexpected minimal DatabaseDataSourceInfo JSON: %s", minDSRaw)
	}

	fullTable := DatabaseTableSchema{
		Schema:        "public",
		Name:          "t_order",
		Kind:          DatabaseTableKindTable,
		Comment:       "Customer orders",
		RowEstimate:   125000,
		DetailsLoaded: true,
		Columns: []DatabaseColumnInfo{
			{
				Name:          "id",
				DataType:      "bigint",
				Nullable:      false,
				DefaultExpr:   "nextval('t_order_id_seq'::regclass)",
				HasDefault:    true,
				PrimaryKey:    true,
				AutoIncrement: true,
				Comment:       "Primary key",
				Ordinal:       1,
			},
			{
				Name:     "user_id",
				DataType: "bigint",
				Nullable: false,
				Ordinal:  2,
			},
		},
		Indexes: []DatabaseIndexInfo{
			{Name: "t_order_pkey", Columns: []string{"id"}, Unique: true, Primary: true, Type: "btree"},
			{Name: "idx_t_order_user_id", Columns: []string{"user_id"}, Type: "btree"},
		},
		ForeignKeys: []DatabaseForeignKeyInfo{
			{
				Name:       "fk_t_order_user",
				Columns:    []string{"user_id"},
				RefSchema:  "public",
				RefTable:   "t_user",
				RefColumns: []string{"id"},
				OnUpdate:   "NO ACTION",
				OnDelete:   "CASCADE",
			},
		},
	}
	tblRaw, err := json.Marshal(fullTable)
	if err != nil {
		t.Fatalf("marshal DatabaseTableSchema: %v", err)
	}
	var tblDecoded DatabaseTableSchema
	if err := json.Unmarshal(tblRaw, &tblDecoded); err != nil {
		t.Fatalf("unmarshal DatabaseTableSchema: %v", err)
	}
	if !reflect.DeepEqual(tblDecoded, fullTable) {
		t.Fatalf("DatabaseTableSchema round-trip mismatch:\ngot:  %+v\nwant: %+v", tblDecoded, fullTable)
	}

	// Verify omitempty on minimal column, table summary, and requests.
	minColRaw, err := json.Marshal(DatabaseColumnInfo{Name: "status", DataType: "varchar(32)", Nullable: true})
	if err != nil {
		t.Fatal(err)
	}
	if string(minColRaw) != `{"name":"status","data_type":"varchar(32)","nullable":true}` {
		t.Fatalf("unexpected minimal DatabaseColumnInfo JSON: %s", minColRaw)
	}

	minSummaryRaw, err := json.Marshal(DatabaseTableSummary{Name: "v_active_users", Kind: DatabaseTableKindView})
	if err != nil {
		t.Fatal(err)
	}
	if string(minSummaryRaw) != `{"name":"v_active_users","kind":"view"}` {
		t.Fatalf("unexpected minimal DatabaseTableSummary JSON: %s", minSummaryRaw)
	}

	minListDSReqRaw, err := json.Marshal(ListDatabaseDataSourcesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if string(minListDSReqRaw) != `{}` {
		t.Fatalf("unexpected minimal ListDatabaseDataSourcesRequest JSON: %s", minListDSReqRaw)
	}

	minSubReqRaw, err := json.Marshal(SubscribeDatabaseSchemaChangesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if string(minSubReqRaw) != `{}` {
		t.Fatalf("unexpected minimal SubscribeDatabaseSchemaChangesRequest JSON: %s", minSubReqRaw)
	}

	// Verify materialized_view constant and schema summary round-trip.
	summary := DatabaseSchemaSummary{Name: "analytics", IsDefault: false, TableCount: 14}
	sumRaw, err := json.Marshal(summary)
	if err != nil {
		t.Fatal(err)
	}
	if string(sumRaw) != `{"name":"analytics","table_count":14}` {
		t.Fatalf("unexpected DatabaseSchemaSummary JSON: %s", sumRaw)
	}
	matView := DatabaseTableSummary{Schema: "analytics", Name: "mv_daily_sales", Kind: DatabaseTableKindMaterializedView}
	mvRaw, err := json.Marshal(matView)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mvRaw), `"kind":"materialized_view"`) {
		t.Fatalf("expected materialized_view kind in JSON: %s", mvRaw)
	}
}

func TestDatabaseV1TypesAreStrictlyCredentialFree(t *testing.T) {
	wireTypes := []any{
		DatabaseDataSourceInfo{},
		DatabaseSchemaSummary{},
		DatabaseColumnInfo{},
		DatabaseIndexInfo{},
		DatabaseForeignKeyInfo{},
		DatabaseTableSummary{},
		DatabaseTableSchema{},
		RegisterDatabaseSchemaProviderRequest{},
		DatabaseSchemaProviderRequest{},
		DatabaseSchemaProviderResponse{},
		NotifyDatabaseSchemaChangedRequest{},
		ListDatabaseDataSourcesRequest{},
		ListDatabaseDataSourcesResponse{},
		ListDatabaseTablesRequest{},
		ListDatabaseTablesResponse{},
		DescribeDatabaseTableRequest{},
		DescribeDatabaseTableResponse{},
		SubscribeDatabaseSchemaChangesRequest{},
		DatabaseSchemaChangeEvent{},
	}
	forbiddenSubstrings := []string{
		"password", "passwd", "secret", "token", "credential", "dsn",
		"username", "host", "port", "filepath", "file_path", "ssh", "tls", "ssl", "query",
	}
	for _, sample := range wireTypes {
		typ := reflect.TypeOf(sample)
		for i := range typ.NumField() {
			field := typ.Field(i)
			nameLower := strings.ToLower(field.Name)
			tagLower := strings.ToLower(field.Tag.Get("json"))
			for _, forbidden := range forbiddenSubstrings {
				if strings.Contains(nameLower, forbidden) || strings.Contains(tagLower, forbidden) {
					t.Fatalf("type %s exposes forbidden credential/connection field %s (json:%q)", typ.Name(), field.Name, field.Tag.Get("json"))
				}
			}
		}
	}
}

func TestDatabaseProviderRegistrationMultiplexedDispatchAndHandleCleanup(t *testing.T) {
	caller := newDatabaseHandleCaller()
	client := NewClient(caller)

	var handledOps []string
	h, err := client.RegisterDatabaseSchemaProvider(RegisterDatabaseSchemaProviderRequest{
		ID:      "nativeidea.database.schema",
		Engines: []string{"postgres", "mysql", "sqlite", "redis"},
	}, func(req DatabaseSchemaProviderRequest) (DatabaseSchemaProviderResponse, error) {
		handledOps = append(handledOps, req.Op)
		switch req.Op {
		case DatabaseProviderOpListDataSources:
			return DatabaseSchemaProviderResponse{
				DataSources: []DatabaseDataSourceInfo{
					{
						ID:            "ds-1",
						Name:          "Local Postgres",
						Engine:        "postgres",
						IsSQL:         true,
						Database:      "appdb",
						DefaultSchema: "public",
						Connected:     true,
						IsActive:      true,
					},
				},
			}, nil
		case DatabaseProviderOpListTables:
			return DatabaseSchemaProviderResponse{
				DataSourceID:  "ds-1",
				Engine:        "postgres",
				DefaultSchema: "public",
				Schemas:       []DatabaseSchemaSummary{{Name: "public", IsDefault: true, TableCount: 2}},
				Tables: []DatabaseTableSummary{
					{
						Schema:        "public",
						Name:          "t_user",
						Kind:          DatabaseTableKindTable,
						DetailsLoaded: true,
						Columns: []DatabaseColumnInfo{
							{Name: "id", DataType: "bigint", Nullable: false, PrimaryKey: true},
						},
					},
					{
						Schema:        "public",
						Name:          "v_user_summary",
						Kind:          DatabaseTableKindView,
						DetailsLoaded: false,
					},
				},
				Truncated: false,
			}, nil
		case DatabaseProviderOpDescribeTable:
			if req.Table == "t_lazy" && req.FetchIfMissing {
				return DatabaseSchemaProviderResponse{
					DataSourceID:  "ds-1",
					Engine:        "postgres",
					Found:         true,
					DetailsLoaded: false,
					Loading:       true,
					Table: &DatabaseTableSchema{
						Schema:        "public",
						Name:          "t_lazy",
						Kind:          DatabaseTableKindTable,
						DetailsLoaded: false,
					},
				}, nil
			}
			return DatabaseSchemaProviderResponse{
				DataSourceID:  "ds-1",
				Engine:        "postgres",
				Found:         true,
				DetailsLoaded: true,
				Table: &DatabaseTableSchema{
					Schema:        "public",
					Name:          req.Table,
					Kind:          DatabaseTableKindTable,
					DetailsLoaded: true,
					Columns: []DatabaseColumnInfo{
						{Name: "id", DataType: "bigint", Nullable: false, PrimaryKey: true, AutoIncrement: true},
						{Name: "email", DataType: "varchar(255)", Nullable: false},
					},
				},
			}, nil
		default:
			return DatabaseSchemaProviderResponse{}, errors.New("unknown op")
		}
	})
	if err != nil || h == 0 {
		t.Fatalf("RegisterDatabaseSchemaProvider: h=%d err=%v", h, err)
	}
	if caller.calls[0].service != ServiceDatabase || caller.calls[0].method != MethodDatabaseRegisterSchemaProvider {
		t.Fatalf("unexpected service/method: %+v", caller.calls[0])
	}
	var decodedReg RegisterDatabaseSchemaProviderRequest
	if err := json.Unmarshal(caller.calls[0].payload, &decodedReg); err != nil {
		t.Fatalf("decode registration request: %v", err)
	}
	if decodedReg.ID != "nativeidea.database.schema" || len(decodedReg.Engines) != 4 {
		t.Fatalf("unexpected registration payload: %+v", decodedReg)
	}

	// 1. Dispatch list_data_sources
	inDS, _ := json.Marshal(DatabaseSchemaProviderRequest{
		Op:            DatabaseProviderOpListDataSources,
		ConnectedOnly: true,
		SQLOnly:       true,
		Engines:       []string{"postgres"},
	})
	outDS, err := caller.dispatch(h, inDS)
	if err != nil {
		t.Fatalf("dispatch list_data_sources: %v", err)
	}
	var respDS DatabaseSchemaProviderResponse
	if err := json.Unmarshal(outDS, &respDS); err != nil {
		t.Fatalf("decode list_data_sources response: %v", err)
	}
	if len(respDS.DataSources) != 1 || respDS.DataSources[0].ID != "ds-1" || !respDS.DataSources[0].IsSQL {
		t.Fatalf("unexpected list_data_sources response: %+v", respDS)
	}

	// 2. Dispatch list_tables
	inTables, _ := json.Marshal(DatabaseSchemaProviderRequest{
		Op:             DatabaseProviderOpListTables,
		DataSourceID:   "ds-1",
		Schema:         "public",
		IncludeViews:   true,
		IncludeColumns: true,
	})
	outTables, err := caller.dispatch(h, inTables)
	if err != nil {
		t.Fatalf("dispatch list_tables: %v", err)
	}
	var respTables DatabaseSchemaProviderResponse
	if err := json.Unmarshal(outTables, &respTables); err != nil {
		t.Fatalf("decode list_tables response: %v", err)
	}
	if len(respTables.Schemas) != 1 || len(respTables.Tables) != 2 || len(respTables.Tables[0].Columns) != 1 {
		t.Fatalf("unexpected list_tables response: %+v", respTables)
	}

	// 3. Dispatch describe_table (cached + lazy loading)
	inDesc, _ := json.Marshal(DatabaseSchemaProviderRequest{
		Op:           DatabaseProviderOpDescribeTable,
		DataSourceID: "ds-1",
		Schema:       "public",
		Table:        "t_user",
	})
	outDesc, err := caller.dispatch(h, inDesc)
	if err != nil {
		t.Fatalf("dispatch describe_table: %v", err)
	}
	var respDesc DatabaseSchemaProviderResponse
	if err := json.Unmarshal(outDesc, &respDesc); err != nil {
		t.Fatalf("decode describe_table response: %v", err)
	}
	if !respDesc.Found || !respDesc.DetailsLoaded || respDesc.Loading || respDesc.Table == nil || len(respDesc.Table.Columns) != 2 {
		t.Fatalf("unexpected describe_table response: %+v", respDesc)
	}

	inLazy, _ := json.Marshal(DatabaseSchemaProviderRequest{
		Op:             DatabaseProviderOpDescribeTable,
		DataSourceID:   "ds-1",
		Schema:         "public",
		Table:          "t_lazy",
		FetchIfMissing: true,
	})
	outLazy, err := caller.dispatch(h, inLazy)
	if err != nil {
		t.Fatalf("dispatch describe_table lazy: %v", err)
	}
	var respLazy DatabaseSchemaProviderResponse
	if err := json.Unmarshal(outLazy, &respLazy); err != nil {
		t.Fatalf("decode describe_table lazy response: %v", err)
	}
	if !respLazy.Found || respLazy.DetailsLoaded || !respLazy.Loading || respLazy.Table == nil || respLazy.Table.Name != "t_lazy" {
		t.Fatalf("unexpected lazy describe_table response: %+v", respLazy)
	}

	// 4. Invalid JSON & handler error propagation inside provider callback.
	if _, err := caller.dispatch(h, []byte("{bad-json")); err == nil {
		t.Fatal("expected JSON decode error in provider callback")
	}
	if _, err := caller.dispatch(h, []byte(`{"op":"bogus"}`)); err == nil || !strings.Contains(err.Error(), "unknown op") {
		t.Fatalf("expected handler error propagation, got %v", err)
	}

	if len(handledOps) != 5 {
		t.Fatalf("expected 5 handled ops, got %v", handledOps)
	}

	// 5. Handle release/close cleans up bound callback.
	if !caller.closeHandle(h) {
		t.Fatal("expected bound provider handle to close cleanly")
	}
	if caller.activeHandles() != 0 {
		t.Fatalf("expected 0 active handles after close, got %d", caller.activeHandles())
	}
	if _, err := caller.dispatch(h, inDS); err == nil {
		t.Fatal("expected closed provider handle dispatch to fail")
	}
}

func TestDatabaseNotifyAndConsumerClientMethods(t *testing.T) {
	caller := newDatabaseHandleCaller()

	listDSOut, _ := json.Marshal(ListDatabaseDataSourcesResponse{
		Available: true,
		DataSources: []DatabaseDataSourceInfo{
			{
				ID:               "ds-pg",
				Name:             "Orders DB",
				Engine:           "postgres",
				IsSQL:            true,
				Database:         "orders",
				DefaultSchema:    "public",
				Connected:        true,
				IsActive:         true,
				ProviderID:       "nativeidea.database.schema",
				ProviderPluginID: "nativeidea.database",
			},
		},
	})
	listTablesOut, _ := json.Marshal(ListDatabaseTablesResponse{
		Available:     true,
		DataSourceID:  "ds-pg",
		Engine:        "postgres",
		DefaultSchema: "public",
		Schemas:       []DatabaseSchemaSummary{{Name: "public", IsDefault: true, TableCount: 1}},
		Tables: []DatabaseTableSummary{
			{Schema: "public", Name: "t_user", Kind: DatabaseTableKindTable, DetailsLoaded: true},
		},
		Truncated: true,
	})
	describeOut, _ := json.Marshal(DescribeDatabaseTableResponse{
		Available:     true,
		Found:         true,
		DetailsLoaded: false,
		Loading:       true,
		DataSourceID:  "ds-pg",
		Engine:        "postgres",
		Table: &DatabaseTableSchema{
			Schema:        "public",
			Name:          "t_user",
			Kind:          DatabaseTableKindTable,
			DetailsLoaded: false,
		},
	})

	caller.respMap[ServiceDatabase+"."+MethodDatabaseListDataSources] = listDSOut
	caller.respMap[ServiceDatabase+"."+MethodDatabaseListTables] = listTablesOut
	caller.respMap[ServiceDatabase+"."+MethodDatabaseDescribeTable] = describeOut

	client := NewClient(caller)

	// 1. NotifyDatabaseSchemaChanged across all lifecycle event kinds.
	eventKinds := []string{
		DatabaseEventProviderRegistered,
		DatabaseEventProviderRemoved,
		DatabaseEventDataSourceConnected,
		DatabaseEventDataSourceDisconnected,
		DatabaseEventDataSourceRemoved,
		DatabaseEventActiveDataSourceChanged,
		DatabaseEventSchemaUpdated,
		DatabaseEventTableDetailsLoaded,
	}
	for i, kind := range eventKinds {
		if err := client.NotifyDatabaseSchemaChanged(NotifyDatabaseSchemaChangedRequest{
			ProviderID:   "nativeidea.database.schema",
			Kind:         kind,
			DataSourceID: "ds-pg",
			Schema:       "public",
			Table:        "t_user",
			Revision:     uint64(i + 1),
		}); err != nil {
			t.Fatalf("NotifyDatabaseSchemaChanged(%s): %v", kind, err)
		}
		last := caller.calls[len(caller.calls)-1]
		if last.service != ServiceDatabase || last.method != MethodDatabaseNotifySchemaChanged {
			t.Fatalf("unexpected notify call: %+v", last)
		}
		var decoded NotifyDatabaseSchemaChangedRequest
		if err := json.Unmarshal(last.payload, &decoded); err != nil {
			t.Fatalf("decode notify payload: %v", err)
		}
		if decoded.Kind != kind || decoded.Revision != uint64(i+1) || decoded.ProviderID != "nativeidea.database.schema" {
			t.Fatalf("unexpected notify payload: %+v", decoded)
		}
	}

	// 2. ListDatabaseDataSources
	dsResp, err := client.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{
		ConnectedOnly: true,
		SQLOnly:       true,
		Engines:       []string{"postgres", "mysql"},
	})
	if err != nil {
		t.Fatalf("ListDatabaseDataSources: %v", err)
	}
	if !dsResp.Available || len(dsResp.DataSources) != 1 || dsResp.DataSources[0].ProviderPluginID != "nativeidea.database" {
		t.Fatalf("unexpected ListDatabaseDataSourcesResponse: %+v", dsResp)
	}

	// 3. ListDatabaseTables
	tablesResp, err := client.ListDatabaseTables(ListDatabaseTablesRequest{
		DataSourceID:   "ds-pg",
		Schema:         "public",
		IncludeViews:   true,
		IncludeColumns: true,
	})
	if err != nil {
		t.Fatalf("ListDatabaseTables: %v", err)
	}
	if !tablesResp.Available || !tablesResp.Truncated || tablesResp.DataSourceID != "ds-pg" || len(tablesResp.Tables) != 1 {
		t.Fatalf("unexpected ListDatabaseTablesResponse: %+v", tablesResp)
	}

	// 4. DescribeDatabaseTable (including Loading: true async introspection response)
	descResp, err := client.DescribeDatabaseTable(DescribeDatabaseTableRequest{
		DataSourceID:   "ds-pg",
		Schema:         "public",
		Table:          "t_user",
		FetchIfMissing: true,
	})
	if err != nil {
		t.Fatalf("DescribeDatabaseTable: %v", err)
	}
	if !descResp.Available || !descResp.Found || descResp.DetailsLoaded || !descResp.Loading || descResp.Table == nil || descResp.Table.Name != "t_user" {
		t.Fatalf("unexpected DescribeDatabaseTableResponse: %+v", descResp)
	}

	// 5. SubscribeDatabaseSchemaChanges + event delivery + handle cleanup.
	var received []DatabaseSchemaChangeEvent
	subErr := errors.New("subscriber failed")
	failNext := false
	subH, err := client.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{
		DataSourceIDs: []string{"ds-pg"},
		Kinds:         []string{DatabaseEventSchemaUpdated, DatabaseEventTableDetailsLoaded},
	}, func(ev DatabaseSchemaChangeEvent) error {
		if failNext {
			return subErr
		}
		received = append(received, ev)
		return nil
	})
	if err != nil || subH == 0 {
		t.Fatalf("SubscribeDatabaseSchemaChanges: h=%d err=%v", subH, err)
	}
	subCall := caller.calls[len(caller.calls)-1]
	if subCall.service != ServiceDatabase || subCall.method != MethodDatabaseSubscribeSchemaChanges {
		t.Fatalf("unexpected subscribe call: %+v", subCall)
	}
	evBytes, _ := json.Marshal(DatabaseSchemaChangeEvent{
		ProviderID:       "nativeidea.database.schema",
		ProviderPluginID: "nativeidea.database",
		Kind:             DatabaseEventTableDetailsLoaded,
		DataSourceID:     "ds-pg",
		Schema:           "public",
		Table:            "t_user",
		Revision:         42,
	})
	if _, err := caller.dispatch(subH, evBytes); err != nil {
		t.Fatalf("dispatch schema change event: %v", err)
	}
	if len(received) != 1 || received[0].Kind != DatabaseEventTableDetailsLoaded || received[0].Revision != 42 || received[0].Table != "t_user" {
		t.Fatalf("unexpected received events: %+v", received)
	}

	// Callback decode error & error propagation.
	if _, err := caller.dispatch(subH, []byte("{bad-json")); err == nil {
		t.Fatal("expected JSON decode error in subscribe callback")
	}
	failNext = true
	if _, err := caller.dispatch(subH, evBytes); !errors.Is(err, subErr) {
		t.Fatalf("expected subscriber error propagation, got %v", err)
	}

	// Close handle detaches subscriber cleanly.
	if !caller.closeHandle(subH) {
		t.Fatal("expected subscriber handle to close cleanly")
	}
	if caller.activeHandles() != 0 {
		t.Fatalf("expected 0 active handles after subscriber close, got %d", caller.activeHandles())
	}
	if _, err := caller.dispatch(subH, evBytes); err == nil {
		t.Fatal("expected dispatch to closed subscriber handle to fail")
	}
}

func TestDatabaseRestrictedModeAvailableFalseDecoding(t *testing.T) {
	caller := newDatabaseHandleCaller()
	caller.respMap[ServiceDatabase+"."+MethodDatabaseListDataSources] = []byte(`{"available":false}`)
	caller.respMap[ServiceDatabase+"."+MethodDatabaseListTables] = []byte(`{"available":false}`)
	caller.respMap[ServiceDatabase+"."+MethodDatabaseDescribeTable] = []byte(`{"available":false,"found":false,"details_loaded":false}`)

	client := NewClient(caller)

	dsResp, err := client.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{})
	if err != nil || dsResp.Available || len(dsResp.DataSources) != 0 {
		t.Fatalf("Restricted Mode ListDatabaseDataSources = %+v, err=%v", dsResp, err)
	}

	tablesResp, err := client.ListDatabaseTables(ListDatabaseTablesRequest{})
	if err != nil || tablesResp.Available || len(tablesResp.Tables) != 0 || len(tablesResp.Schemas) != 0 {
		t.Fatalf("Restricted Mode ListDatabaseTables = %+v, err=%v", tablesResp, err)
	}

	descResp, err := client.DescribeDatabaseTable(DescribeDatabaseTableRequest{Table: "t_user"})
	if err != nil || descResp.Available || descResp.Found || descResp.DetailsLoaded || descResp.Loading || descResp.Table != nil {
		t.Fatalf("Restricted Mode DescribeDatabaseTable = %+v, err=%v", descResp, err)
	}
}

func TestDatabaseValidationAndErrorHandling(t *testing.T) {
	caller := newDatabaseHandleCaller()
	client := NewClient(caller)

	validProviderHandler := func(DatabaseSchemaProviderRequest) (DatabaseSchemaProviderResponse, error) {
		return DatabaseSchemaProviderResponse{}, nil
	}
	validSubHandler := func(DatabaseSchemaChangeEvent) error { return nil }

	// 1. RegisterDatabaseSchemaProvider invalid args
	invalidRegs := []struct {
		name    string
		req     RegisterDatabaseSchemaProviderRequest
		handler func(DatabaseSchemaProviderRequest) (DatabaseSchemaProviderResponse, error)
	}{
		{"empty id", RegisterDatabaseSchemaProviderRequest{ID: ""}, validProviderHandler},
		{"whitespace id", RegisterDatabaseSchemaProviderRequest{ID: "   "}, validProviderHandler},
		{"nul in id", RegisterDatabaseSchemaProviderRequest{ID: "db\x00provider"}, validProviderHandler},
		{"nul in engine", RegisterDatabaseSchemaProviderRequest{ID: "db.provider", Engines: []string{"postgres\x00"}}, validProviderHandler},
		{"nil handler", RegisterDatabaseSchemaProviderRequest{ID: "db.provider"}, nil},
	}
	for _, tc := range invalidRegs {
		if _, err := client.RegisterDatabaseSchemaProvider(tc.req, tc.handler); err == nil {
			t.Fatalf("RegisterDatabaseSchemaProvider(%s): expected validation error", tc.name)
		}
	}

	// 2. NotifyDatabaseSchemaChanged invalid args
	invalidNotifies := []struct {
		name string
		req  NotifyDatabaseSchemaChangedRequest
	}{
		{"empty provider_id", NotifyDatabaseSchemaChangedRequest{ProviderID: "", Kind: DatabaseEventSchemaUpdated}},
		{"whitespace provider_id", NotifyDatabaseSchemaChangedRequest{ProviderID: "\t", Kind: DatabaseEventSchemaUpdated}},
		{"empty kind", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: ""}},
		{"whitespace kind", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: "  "}},
		{"nul in provider_id", NotifyDatabaseSchemaChangedRequest{ProviderID: "p\x001", Kind: DatabaseEventSchemaUpdated}},
		{"nul in kind", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: "schema\x00updated"}},
		{"nul in data_source_id", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: DatabaseEventSchemaUpdated, DataSourceID: "ds\x001"}},
		{"nul in schema", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: DatabaseEventSchemaUpdated, Schema: "pub\x00lic"}},
		{"nul in table", NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: DatabaseEventSchemaUpdated, Table: "t\x00user"}},
	}
	for _, tc := range invalidNotifies {
		if err := client.NotifyDatabaseSchemaChanged(tc.req); err == nil {
			t.Fatalf("NotifyDatabaseSchemaChanged(%s): expected validation error", tc.name)
		}
	}

	// 3. ListDatabaseDataSources invalid args
	if _, err := client.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{Engines: []string{"mysql\x00"}}); err == nil {
		t.Fatal("ListDatabaseDataSources(nul engine): expected validation error")
	}

	// 4. ListDatabaseTables invalid args
	if _, err := client.ListDatabaseTables(ListDatabaseTablesRequest{DataSourceID: "ds\x001"}); err == nil {
		t.Fatal("ListDatabaseTables(nul data_source_id): expected validation error")
	}
	if _, err := client.ListDatabaseTables(ListDatabaseTablesRequest{Schema: "public\x00"}); err == nil {
		t.Fatal("ListDatabaseTables(nul schema): expected validation error")
	}

	// 5. DescribeDatabaseTable invalid args
	invalidDescribes := []struct {
		name string
		req  DescribeDatabaseTableRequest
	}{
		{"empty table", DescribeDatabaseTableRequest{Table: ""}},
		{"whitespace table", DescribeDatabaseTableRequest{Table: " \n "}},
		{"nul in table", DescribeDatabaseTableRequest{Table: "users\x00"}},
		{"nul in schema", DescribeDatabaseTableRequest{Schema: "public\x00", Table: "users"}},
		{"nul in data_source_id", DescribeDatabaseTableRequest{DataSourceID: "ds\x001", Table: "users"}},
	}
	for _, tc := range invalidDescribes {
		if _, err := client.DescribeDatabaseTable(tc.req); err == nil {
			t.Fatalf("DescribeDatabaseTable(%s): expected validation error", tc.name)
		}
	}

	// 6. SubscribeDatabaseSchemaChanges invalid args
	if _, err := client.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{}, nil); err == nil {
		t.Fatal("SubscribeDatabaseSchemaChanges(nil callback): expected validation error")
	}
	if _, err := client.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{DataSourceIDs: []string{"ds\x001"}}, validSubHandler); err == nil {
		t.Fatal("SubscribeDatabaseSchemaChanges(nul data_source_ids): expected validation error")
	}
	if _, err := client.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{Kinds: []string{"schema\x00updated"}}, validSubHandler); err == nil {
		t.Fatal("SubscribeDatabaseSchemaChanges(nul kinds): expected validation error")
	}

	// Every invalid call above must fail before invoking the host.
	if caller.callCount() != 0 {
		t.Fatalf("expected 0 host calls for invalid arguments, got %d", caller.callCount())
	}

	// 7. Nil client / nil caller defensive checks.
	for _, c := range []*Client{nil, NewClient(nil)} {
		if _, err := c.RegisterDatabaseSchemaProvider(RegisterDatabaseSchemaProviderRequest{ID: "p1"}, validProviderHandler); err == nil {
			t.Fatal("expected error from nil client/caller on RegisterDatabaseSchemaProvider")
		}
		if err := c.NotifyDatabaseSchemaChanged(NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: DatabaseEventSchemaUpdated}); err == nil {
			t.Fatal("expected error from nil client/caller on NotifyDatabaseSchemaChanged")
		}
		if _, err := c.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{}); err == nil {
			t.Fatal("expected error from nil client/caller on ListDatabaseDataSources")
		}
		if _, err := c.ListDatabaseTables(ListDatabaseTablesRequest{}); err == nil {
			t.Fatal("expected error from nil client/caller on ListDatabaseTables")
		}
		if _, err := c.DescribeDatabaseTable(DescribeDatabaseTableRequest{Table: "t_user"}); err == nil {
			t.Fatal("expected error from nil client/caller on DescribeDatabaseTable")
		}
		if _, err := c.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{}, validSubHandler); err == nil {
			t.Fatal("expected error from nil client/caller on SubscribeDatabaseSchemaChanges")
		}
	}

	// 8. Host error propagation and malformed host response JSON decoding.
	hostErr := errors.New("host busy")
	errCaller := newDatabaseHandleCaller()
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseRegisterSchemaProvider] = hostErr
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseNotifySchemaChanged] = hostErr
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseListDataSources] = hostErr
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseListTables] = hostErr
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseDescribeTable] = hostErr
	errCaller.errMap[ServiceDatabase+"."+MethodDatabaseSubscribeSchemaChanges] = hostErr
	errClient := NewClient(errCaller)

	if _, err := errClient.RegisterDatabaseSchemaProvider(RegisterDatabaseSchemaProviderRequest{ID: "p1"}, validProviderHandler); !errors.Is(err, hostErr) {
		t.Fatalf("RegisterDatabaseSchemaProvider host err = %v", err)
	}
	if err := errClient.NotifyDatabaseSchemaChanged(NotifyDatabaseSchemaChangedRequest{ProviderID: "p1", Kind: DatabaseEventSchemaUpdated}); !errors.Is(err, hostErr) {
		t.Fatalf("NotifyDatabaseSchemaChanged host err = %v", err)
	}
	if _, err := errClient.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{}); !errors.Is(err, hostErr) {
		t.Fatalf("ListDatabaseDataSources host err = %v", err)
	}
	if _, err := errClient.ListDatabaseTables(ListDatabaseTablesRequest{}); !errors.Is(err, hostErr) {
		t.Fatalf("ListDatabaseTables host err = %v", err)
	}
	if _, err := errClient.DescribeDatabaseTable(DescribeDatabaseTableRequest{Table: "t_user"}); !errors.Is(err, hostErr) {
		t.Fatalf("DescribeDatabaseTable host err = %v", err)
	}
	if _, err := errClient.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{}, validSubHandler); !errors.Is(err, hostErr) {
		t.Fatalf("SubscribeDatabaseSchemaChanges host err = %v", err)
	}

	badJSONCaller := newDatabaseHandleCaller()
	badJSONCaller.respMap[ServiceDatabase+"."+MethodDatabaseListDataSources] = []byte("{bad")
	badJSONCaller.respMap[ServiceDatabase+"."+MethodDatabaseListTables] = []byte("{bad")
	badJSONCaller.respMap[ServiceDatabase+"."+MethodDatabaseDescribeTable] = []byte("{bad")
	badClient := NewClient(badJSONCaller)

	if _, err := badClient.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{}); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error for ListDatabaseDataSources, got %v", err)
	}
	if _, err := badClient.ListDatabaseTables(ListDatabaseTablesRequest{}); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error for ListDatabaseTables, got %v", err)
	}
	if _, err := badClient.DescribeDatabaseTable(DescribeDatabaseTableRequest{Table: "t_user"}); err == nil || !strings.Contains(err.Error(), "decode") {
		t.Fatalf("expected decode error for DescribeDatabaseTable, got %v", err)
	}
}

func TestDatabaseConcurrentAccessRaceSafety(t *testing.T) {
	caller := newDatabaseHandleCaller()
	caller.respMap[ServiceDatabase+"."+MethodDatabaseListDataSources], _ = json.Marshal(ListDatabaseDataSourcesResponse{Available: true})
	caller.respMap[ServiceDatabase+"."+MethodDatabaseListTables], _ = json.Marshal(ListDatabaseTablesResponse{Available: true})
	caller.respMap[ServiceDatabase+"."+MethodDatabaseDescribeTable], _ = json.Marshal(DescribeDatabaseTableResponse{Available: true, Found: true, DetailsLoaded: true})

	client := NewClient(caller)

	provH, err := client.RegisterDatabaseSchemaProvider(RegisterDatabaseSchemaProviderRequest{
		ID:      "nativeidea.database.schema",
		Engines: []string{"postgres"},
	}, func(req DatabaseSchemaProviderRequest) (DatabaseSchemaProviderResponse, error) {
		return DatabaseSchemaProviderResponse{Found: true, DetailsLoaded: true}, nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	eventCount := 0
	subH, err := client.SubscribeDatabaseSchemaChanges(SubscribeDatabaseSchemaChangesRequest{}, func(ev DatabaseSchemaChangeEvent) error {
		mu.Lock()
		eventCount++
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	const workers = 16
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			if _, err := client.ListDatabaseDataSources(ListDatabaseDataSourcesRequest{SQLOnly: true}); err != nil {
				t.Errorf("worker %d ListDatabaseDataSources: %v", idx, err)
			}
			if _, err := client.ListDatabaseTables(ListDatabaseTablesRequest{DataSourceID: "ds-1"}); err != nil {
				t.Errorf("worker %d ListDatabaseTables: %v", idx, err)
			}
			if _, err := client.DescribeDatabaseTable(DescribeDatabaseTableRequest{Table: "t_user"}); err != nil {
				t.Errorf("worker %d DescribeDatabaseTable: %v", idx, err)
			}
			if err := client.NotifyDatabaseSchemaChanged(NotifyDatabaseSchemaChangedRequest{
				ProviderID: "nativeidea.database.schema",
				Kind:       DatabaseEventSchemaUpdated,
				Revision:   uint64(idx + 1),
			}); err != nil {
				t.Errorf("worker %d NotifyDatabaseSchemaChanged: %v", idx, err)
			}
			if _, err := caller.dispatch(provH, []byte(`{"op":"describe_table","table":"t_user"}`)); err != nil {
				t.Errorf("worker %d provider dispatch: %v", idx, err)
			}
			if _, err := caller.dispatch(subH, []byte(`{"kind":"schema_updated"}`)); err != nil {
				t.Errorf("worker %d subscriber dispatch: %v", idx, err)
			}
		}(i)
	}
	wg.Wait()

	mu.Lock()
	gotEvents := eventCount
	mu.Unlock()
	if gotEvents != workers {
		t.Fatalf("expected %d events, got %d", workers, gotEvents)
	}

	if !caller.closeHandle(provH) || !caller.closeHandle(subH) || caller.activeHandles() != 0 {
		t.Fatalf("expected both handles to close cleanly, active=%d", caller.activeHandles())
	}
}
