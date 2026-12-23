package packet

import (
	"github.com/helix-bedrock/protocol"
)

const (
	PlayerVideoCaptureActionStart = iota
	PlayerVideoCaptureActionStop
)

// PlayerVideoCapture packet is sent by the server to start or stop video recording for a player. This packet
// only works on development builds and has no effect on retail builds. When recording, the client will save
// individual frames to '/LocalCache/minecraftpe' in the format 'FilePrefix%d.png'.
//
// BDS writes two video capture actions, StartVideoCapture first and StopVideoCapture second, both always.
type PlayerVideoCapture struct {
	// StartVideoCapture is the first video capture action.
	StartVideoCapture VideoCaptureAction
	// StopVideoCapture is the second video capture action.
	StopVideoCapture VideoCaptureAction
}

// VideoCaptureAction is a start or stop action of a PlayerVideoCapture packet. Its zero value is not BDS's
// default: use NewVideoCaptureStart for that (start, 30 frames a second, prefix "Frame_").
type VideoCaptureAction struct {
	// Action is one of the PlayerVideoCaptureAction constants above.
	Action uint32
	// FrameRate is the frame rate at which the video is recorded. It is only used when Action is
	// PlayerVideoCaptureActionStart. A higher frame rate records more frames, but also adds noticeable lag.
	FrameRate uint32
	// FilePrefix is the prefix of the file name the frames are saved under. It is only used when Action is
	// PlayerVideoCaptureActionStart.
	FilePrefix string
}

// DefaultFramePrefix is the file name prefix of the frames in BDS's default video capture action.
const DefaultFramePrefix = "Frame_"

// NewVideoCaptureStart returns BDS's default video capture action: start, 30 frames a second, prefix
// DefaultFramePrefix.
func NewVideoCaptureStart() VideoCaptureAction {
	return VideoCaptureAction{Action: PlayerVideoCaptureActionStart, FrameRate: 30, FilePrefix: DefaultFramePrefix}
}

// ID returns the packet's ID.
func (*PlayerVideoCapture) ID() uint32 {
	return IDPlayerVideoCapture
}

func (pk *PlayerVideoCapture) Marshal(io protocol.IO) {
	pk.StartVideoCapture.marshal(io)
	pk.StopVideoCapture.marshal(io)
}

// marshal encodes/decodes the action as BDS's variant: the case index, then the start case's fields.
func (x *VideoCaptureAction) marshal(io protocol.IO) {
	io.Varuint32(&x.Action)
	switch x.Action {
	case PlayerVideoCaptureActionStart:
		io.Uint32(&x.FrameRate)
		io.String(&x.FilePrefix)
	case PlayerVideoCaptureActionStop:
	default:
		io.UnknownEnumOption(x.Action, "video capture action")
	}
}
