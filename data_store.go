package protocol

const (
	DataStoreChangeTypeUpdate = iota
	DataStoreChangeTypeChange
	DataStoreChangeTypeRemoval
)

const (
	DataStoreValueDouble = iota
	DataStoreValueBoolean
	DataStoreValueString
)

// DataStoreChangeEntry represents a single entry in the data store changes array.
type DataStoreChangeEntry struct {
	// ChangeType is the type of change. It is one of the DataStoreChangeType constants.
	ChangeType uint32
	// Update is set if ChangeType is DataStoreChangeTypeUpdate.
	Update DataStoreUpdate
	// Change is set if ChangeType is DataStoreChangeTypeChange.
	Change DataStoreChange
	// Removal is set if ChangeType is DataStoreChangeTypeRemoval.
	Removal DataStoreRemoval
}

// Marshal encodes/decodes a DataStoreChangeEntry.
func (x *DataStoreChangeEntry) Marshal(r IO) {
	r.Varuint32(&x.ChangeType)
	switch x.ChangeType {
	case DataStoreChangeTypeUpdate:
		Single(r, &x.Update)
	case DataStoreChangeTypeChange:
		Single(r, &x.Change)
	case DataStoreChangeTypeRemoval:
		r.String(&x.Removal.VariableName)
	default:
		r.UnknownEnumOption(x.ChangeType, "data store change type")
	}
}

// DataStoreValue is the value of a data store variable: a double, a bool or a string.
type DataStoreValue struct {
	// Type is one of the DataStoreValue constants.
	Type uint32
	// Double is set if Type is DataStoreValueDouble.
	Double float64
	// Bool is set if Type is DataStoreValueBoolean.
	Bool bool
	// String is set if Type is DataStoreValueString.
	String string
}

// Marshal encodes/decodes a DataStoreValue.
func (x *DataStoreValue) Marshal(r IO) {
	r.Varuint32(&x.Type)
	switch x.Type {
	case DataStoreValueDouble:
		r.Float64(&x.Double)
	case DataStoreValueBoolean:
		r.Bool(&x.Bool)
	case DataStoreValueString:
		r.String(&x.String)
	default:
		r.UnknownEnumOption(x.Type, "data store value type")
	}
}

// DataStoreUpdate sets a data store variable.
type DataStoreUpdate struct {
	// VariableName is the name of the variable.
	VariableName string
	// Value is the variable's new value.
	Value DataStoreValue
	// UpdateCount counts the updates made to the variable.
	UpdateCount uint32
}

// Marshal encodes/decodes a DataStoreUpdate.
func (x *DataStoreUpdate) Marshal(r IO) {
	r.String(&x.VariableName)
	Single(r, &x.Value)
	r.Uint32(&x.UpdateCount)
}

// DataStoreChange reports that a data store variable changed.
type DataStoreChange struct {
	// VariableName is the name of the variable.
	VariableName string
	// UpdateCount counts the updates made to the variable.
	UpdateCount uint32
	// NewValue is the variable's new value.
	NewValue DataStoreValue
}

// Marshal encodes/decodes a DataStoreChange.
func (x *DataStoreChange) Marshal(r IO) {
	r.String(&x.VariableName)
	r.Uint32(&x.UpdateCount)
	Single(r, &x.NewValue)
}

// DataStoreRemoval removes a data store variable.
type DataStoreRemoval struct {
	// VariableName is the name of the variable.
	VariableName string
}
