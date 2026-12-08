package packet

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/google/uuid"
	"github.com/helix-bedrock/protocol"
)

// The IDs and enum values below are read from the protocol schemas BDS 1.26.70.3 generates.
func TestV1_26_70PacketIDs(t *testing.T) {
	want := map[uint32]Packet{
		361: &Chat{},
		362: &ServerboundRequestOnlineMusicPlayback{},
		363: &ClientboundOnlineMusicPlaybackResponse{},
		364: &PlayerToggleArmorVisibilityRequest{},
		365: &ClientboundMusicPlaybackFailure{},
		366: &VirtualContainerOpen{},
		367: &VirtualContainerClose{},
	}
	for id, pk := range want {
		if pk.ID() != id {
			t.Errorf("%T: ID %d, want %d", pk, pk.ID(), id)
		}
	}
	checks := []struct {
		name      string
		got, want int
	}{
		{"ContainerTypeDiscPress", protocol.ContainerTypeDiscPress, 38},
		{"ContainerVirtual", protocol.ContainerVirtual, 71},
		{"ContainerDiscPressBlock", protocol.ContainerDiscPressBlock, 67},
		{"PlayerActionSwapOffhand", protocol.PlayerActionSwapOffhand, 38},
		{"InputFlagSwapOffhand", InputFlagSwapOffhand, 65},
		{"InputModeGamePadAndMouse", InputModeGamePadAndMouse, 5},
		{"StackRequestActionCraftDiscPress", protocol.StackRequestActionCraftDiscPress, 18},
		{"DisconnectReasonBrokenData", int(DisconnectReasonBrokenData), 159},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", c.name, c.got, c.want)
		}
	}
	for n, name := range map[int]string{614: "convert_to_frostbite", 619: "imitate.frostbite", 620: "undefined"} {
		if got := SoundEventName(n); got != name {
			t.Errorf("SoundEventName(%d) = %q, want %q", n, got, name)
		}
	}
}

func TestV1_26_70RoundTrip(t *testing.T) {
	passenger := protocol.Option(protocol.PassengerOfBlockData{
		BlockPosition: protocol.BlockPos{1, -2, 3}, Offset: mgl32.Vec3{0.5, 1, 0.5}, EmoteType: protocol.PassengerOfBlockEmoteLaying,
		BlockType: 0x1122334455667788, PackUUID: uuid.New(),
	})
	sound := PlaySound{SoundName: "record.flurry", Volume: 1, Pitch: 1, StartDelaySeconds: protocol.Option(float32(2)),
		AttachOptions: protocol.Option(protocol.SoundAttachOptions{EntityRuntimeID: 7})}
	value := func(t uint32) protocol.DataStoreValue {
		return protocol.DataStoreValue{Type: t, Double: 1.5, Bool: true, String: "s"}
	}
	packets := []Packet{
		&Chat{SignedChat: protocol.SignedChat{KeyID: "k", AuthorName: "Steve", Signature: "sig"}, RoomID: protocol.Option("room"),
			Formatting: protocol.Option(protocol.ChatFormatting{NamePrefix: protocol.Option("<"), MessagePostfix: protocol.Option("!")})},
		&ServerboundRequestOnlineMusicPlayback{RequestID: 3, SoundEventName: "record.flurry"},
		&ClientboundOnlineMusicPlaybackResponse{RequestID: 3, State: MusicPlaybackStateOnline, SharedMetadata: "a.b.c", PlaybackContent: "d.e.f"},
		&PlayerToggleArmorVisibilityRequest{HideArmor: true},
		&ClientboundMusicPlaybackFailure{Failures: []MusicPlaybackFailure{{State: MusicPlaybackStateNotFound, Description: "gone"}}},
		&VirtualContainerOpen{ContainerID: protocol.ContainerVirtual, SessionID: 300, Title: "box", Slots: []protocol.ItemInstance{{}}},
		&VirtualContainerClose{SessionID: 300, Kind: VirtualContainerCloseKindConfirmed, Cause: VirtualContainerCloseCauseUserClosed},
		&SetPassengerOfBlock{EntityUniqueID: 9, PassengerOfBlock: passenger},
		&PlaySound{SoundName: "note", Volume: 1, Pitch: 1, StartDelaySeconds: protocol.Option(float32(0.5)), AttachOptions: sound.AttachOptions},
		&ClientboundPlayAudioContent{SharedMetadata: "a", PlaybackContent: "b", PlaybackType: AudioContentPlaybackConcurrentMusic, Sound: sound},
		&ResourcePackStack{EditorPackTypes: EditorPackTypeAnnotation},
		&Text{TextType: TextTypeTranslation, Message: "chat.type.text", Parameters: []string{"a"}, Queue: true},
		&CommandBlockUpdate{Block: true, Command: "say", LastOutputIsRawMessage: true},
		&CommandOutput{OutputType: 3, OutputMessages: []protocol.CommandOutputMessage{{Message: "m", RawMessage: protocol.Option("raw")}}},
		&Transfer{Address: "a", Port: 19132, TransferSettings: protocol.Option(protocol.TransferUIOptions{
			TitleText: protocol.Option("Moving"), CancelButtonDelaySeconds: protocol.Option(float32(3))})},
		&StructureBlockUpdate{StructureName: "house", KeepStructureVoid: true},
		&NetworkSettings{CompressionThreshold: 1, SCTPRecoveryProfile: SCTPRecoveryProfileBalanced},
		&ClientBoundDataStore{Updates: []protocol.DataStoreChangeEntry{
			{ChangeType: protocol.DataStoreChangeTypeUpdate, Update: protocol.DataStoreUpdate{VariableName: "v", Value: value(protocol.DataStoreValueString), UpdateCount: 2}},
			{ChangeType: protocol.DataStoreChangeTypeChange, Change: protocol.DataStoreChange{VariableName: "v", UpdateCount: 3, NewValue: value(protocol.DataStoreValueDouble)}},
			{ChangeType: protocol.DataStoreChangeTypeRemoval, Removal: protocol.DataStoreRemoval{VariableName: "v"}},
		}},
		&ServerBoundDataStore{Update: protocol.DataStoreUpdate{VariableName: "v", Value: value(protocol.DataStoreValueBoolean)}},
	}
	for _, want := range packets {
		var buf bytes.Buffer
		want.Marshal(protocol.NewWriter(&buf, 0))
		got := reflect.New(reflect.TypeOf(want).Elem()).Interface().(Packet)
		src := bytes.NewReader(buf.Bytes())
		got.Marshal(protocol.NewReader(src, 0, false))
		if src.Len() != 0 {
			t.Errorf("%T: %d bytes left unread", want, src.Len())
		}
		var again bytes.Buffer
		got.Marshal(protocol.NewWriter(&again, 0))
		if !bytes.Equal(again.Bytes(), buf.Bytes()) {
			t.Errorf("%T round trip:\ngot  %x\nwant %x", want, again.Bytes(), buf.Bytes())
		}
	}
}
