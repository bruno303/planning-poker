package protocolmap

import (
	"reflect"
	"testing"
	"time"

	"planning-poker/internal/application/planningpoker/usecase/dto"
	"planning-poker/internal/domain/entity"
	"planning-poker/internal/protocol"

	"github.com/samber/lo"
)

func TestRoomState(t *testing.T) {
	startedAt := time.Date(2026, time.September, 3, 12, 0, 0, 0, time.UTC)
	votedAt := time.Date(2026, time.September, 3, 12, 1, 0, 0, time.UTC)
	vote := "5"
	app := dto.RoomState{
		StartedAt: &startedAt,
		Deck: dto.DeckDescriptor{
			ID:    "t-shirt",
			Name:  "T-shirt",
			Kind:  entity.DeckKindCategorical,
			Cards: []string{"XS", "S"},
		},
		CurrentStory: "Story 1",
		Reveal:       true,
		Participants: []dto.Participant{
			{
				ID:          "client-1",
				Name:        "Alice",
				Vote:        &vote,
				HasVoted:    true,
				VotedAt:     &votedAt,
				IsSpectator: false,
				IsOwner:     true,
			},
		},
		Result:             lo.ToPtr(float32(5)),
		MostAppearingVotes: []string{"5", "3"},
		Consensus:          lo.ToPtr(dto.ConsensusLevel("Medium")),
		LowestVote:         lo.ToPtr("3"),
		HighestVote:        lo.ToPtr("8"),
		VoteRange:          lo.ToPtr(5),
		VoteSpread:         lo.ToPtr(2),
		SpecialVoteCount:   lo.ToPtr(1),
		BacklogMode:        lo.ToPtr(true),
		Stories: []dto.Story{
			{
				ID:                 "story-1",
				Name:               "Story 1",
				Result:             lo.ToPtr(float32(5)),
				MostAppearingVotes: []string{"5", "3"},
				Voted:              true,
			},
		},
		CurrentStoryIndex: lo.ToPtr(0),
		RoomVersion:       4,
	}

	want := protocol.RoomState{
		Type:      protocol.MessageTypeRoomState,
		StartedAt: &startedAt,
		Deck: protocol.DeckDescriptor{
			ID:    "t-shirt",
			Name:  "T-shirt",
			Kind:  protocol.DeckKindCategorical,
			Cards: []string{"XS", "S"},
		},
		CurrentStory: "Story 1",
		Reveal:       true,
		Participants: []protocol.Participant{
			{
				ID:          "client-1",
				Name:        "Alice",
				Vote:        &vote,
				HasVoted:    true,
				VotedAt:     &votedAt,
				IsSpectator: false,
				IsOwner:     true,
			},
		},
		Result:             lo.ToPtr(float32(5)),
		MostAppearingVotes: []string{"5", "3"},
		Consensus:          lo.ToPtr(protocol.ConsensusLevelMedium),
		LowestVote:         lo.ToPtr("3"),
		HighestVote:        lo.ToPtr("8"),
		VoteRange:          lo.ToPtr(5),
		VoteSpread:         lo.ToPtr(2),
		SpecialVoteCount:   lo.ToPtr(1),
		BacklogMode:        lo.ToPtr(true),
		Stories: []protocol.Story{
			{
				ID:                 "story-1",
				Name:               "Story 1",
				Result:             lo.ToPtr(float32(5)),
				MostAppearingVotes: []string{"5", "3"},
				Voted:              true,
			},
		},
		CurrentStoryIndex: lo.ToPtr(0),
		RoomVersion:       4,
	}

	got := RoomState(app)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RoomState() = %+v, want %+v", got, want)
	}
}

func TestRoomStateHandlesEmptyCollectionsAndNilConsensus(t *testing.T) {
	got := RoomState(dto.RoomState{})

	if got.Type != protocol.MessageTypeRoomState {
		t.Errorf("Type = %q, want %q", got.Type, protocol.MessageTypeRoomState)
	}
	if got.Consensus != nil {
		t.Errorf("Consensus = %+v, want nil", got.Consensus)
	}
	if got.Participants == nil || len(got.Participants) != 0 {
		t.Errorf("Participants = %#v, want empty non-nil slice", got.Participants)
	}
	if got.Stories == nil || len(got.Stories) != 0 {
		t.Errorf("Stories = %#v, want empty non-nil slice", got.Stories)
	}
}

func TestUpdateClientID(t *testing.T) {
	got := UpdateClientID(dto.UpdateClientID{ClientID: "client-123"})
	want := protocol.UpdateClientID{
		Type:     protocol.MessageTypeUpdateClientID,
		ClientID: "client-123",
	}
	if got != want {
		t.Errorf("UpdateClientID() = %+v, want %+v", got, want)
	}
}

func TestKicked(t *testing.T) {
	got := Kicked(dto.Kicked{})
	want := protocol.Kicked{Type: protocol.MessageTypeKicked}
	if got != want {
		t.Errorf("Kicked() = %+v, want %+v", got, want)
	}
}

func TestToProtocol(t *testing.T) {
	appState := dto.RoomState{
		CurrentStory: "Story 1",
		Deck: dto.DeckDescriptor{
			ID:   "fibonacci",
			Name: "Fibonacci",
			Kind: entity.DeckKindNumeric,
		},
		Stories:      []dto.Story{},
		RoomVersion:  7,
		BacklogMode:  lo.ToPtr(false),
		Participants: []dto.Participant{},
	}
	statePtr := &appState
	appUpdate := dto.UpdateClientID{ClientID: "client-1"}
	updatePtr := &appUpdate
	appKicked := dto.Kicked{}
	kickedPtr := &appKicked

	protoState := protocol.RoomState{Type: protocol.MessageTypeRoomState, RoomVersion: 9}
	stale := protocol.StaleCommand{Type: protocol.MessageTypeStaleCommand, RoomVersion: 3}
	ack := protocol.CommandAck{Type: protocol.MessageTypeCommandAck, CommandID: "command-1"}
	rawPayload := []byte(`{"type":"raw"}`)
	rawMap := map[string]any{"type": "raw"}
	type unknown struct{ Value string }
	unknownValue := unknown{Value: "keep"}

	cases := []struct {
		name  string
		input any
		want  any
	}{
		{name: "room state value", input: appState, want: RoomState(appState)},
		{name: "room state pointer", input: statePtr, want: RoomState(appState)},
		{name: "update client id value", input: appUpdate, want: UpdateClientID(appUpdate)},
		{name: "update client id pointer", input: updatePtr, want: UpdateClientID(appUpdate)},
		{name: "kicked value", input: appKicked, want: Kicked(appKicked)},
		{name: "kicked pointer", input: kickedPtr, want: Kicked(appKicked)},
		{name: "nil room state pointer passes through", input: (*dto.RoomState)(nil), want: (*dto.RoomState)(nil)},
		{name: "protocol room state passes through", input: protoState, want: protoState},
		{name: "protocol stale command passes through", input: stale, want: stale},
		{name: "protocol command ack passes through", input: ack, want: ack},
		{name: "raw json bytes pass through", input: rawPayload, want: rawPayload},
		{name: "map payload passes through", input: rawMap, want: rawMap},
		{name: "unknown struct passes through", input: unknownValue, want: unknownValue},
		{name: "nil passes through", input: nil, want: nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ToProtocol(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ToProtocol(%#v) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}
