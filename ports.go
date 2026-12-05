package flownodes

const (
	// TODO: is is not all types/names of ports
	// TODO: MAYBE: separate port types and port names

	PortFrame      = "frame"
	PortObjects    = "objects"
	PortString     = "string"
	PortNumber     = "number"
	PortMap        = "map"
	PortBytes      = "bytes"
	PortAny        = "any"
	PortSourceInfo = "sourceinfo"
	PortRegion     = "region"
	PortEmpty      = ""

	// PortAsterisk usually used when no requirements for specific incoming data
	PortAsterisk = "*"
)

const (
	PortModeOne    = "one"
	PortModeLot    = "lot"
	PortModeAll    = "all"
	PortModeStream = "stream"
)

// Port on the Node, contains name and type
// should be impossible to connect ports of different types
type Port struct {
	// port name, like status, frame, objects, or something other,
	// optional, if not specified, frontend should use port type as name
	Name string `yaml:"name,omitempty" json:"name" jsonschema:"description=Port name used to reference it in flow links"`

	// port type defines the type of data that can be transmitted over this port
	// frontend should prohibit the connection of ports of different types to each other
	Type string `yaml:"type" json:"type" jsonschema:"description=Type data of the port."`

	// text description of the port
	Desc string `yaml:"desc,omitempty" json:"desc,omitempty" jsonschema:"description=Human readable description of the port and its data."`

	// optional flag, not work with mode:stream
	Optional bool `yaml:"optional,omitempty" json:"optional,omitempty" jsonschema:"description=For input ports in one / lot / all mode. Allow the node to run with this input missing or incomplete once no more data can arrive."`

	// port mode:
	// one - pick first data and mark port is completed, all other links to it port will be ignored
	// lot - pick at least one link, all other links will be merged, but not wait when all links executed
	// all - wait when all links executed, mode by default if mode not specified
	// stream - execute destination node directly, without mergeData
	Mode string `yaml:"mode,omitempty" json:"mode,omitempty" jsonschema:"description=Input port mode. With one or lot the port is ready after one incoming link. one keeps a single value while lot merges available values. all waits for every incoming link. stream execute destination node directly, without mergeData."`
}
