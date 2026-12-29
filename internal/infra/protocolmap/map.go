package protocolmap

import (
	"planning-poker/internal/application/planningpoker/usecase/dto"
	"planning-poker/internal/protocol"
)

func RoomState(state dto.RoomState) protocol.RoomState {
	return protocol.RoomState{
		Type:               protocol.MessageTypeRoomState,
		StartedAt:          state.StartedAt,
		Deck:               DeckDescriptor(state.Deck),
		CurrentStory:       state.CurrentStory,
		Reveal:             state.Reveal,
		Participants:       Participants(state.Participants),
		Result:             state.Result,
		MostAppearingVotes: state.MostAppearingVotes,
		Consensus:          consensusLevel(state.Consensus),
		LowestVote:         state.LowestVote,
		HighestVote:        state.HighestVote,
		VoteRange:          state.VoteRange,
		VoteSpread:         state.VoteSpread,
		SpecialVoteCount:   state.SpecialVoteCount,
		BacklogMode:        state.BacklogMode,
		Stories:            Stories(state.Stories),
		CurrentStoryIndex:  state.CurrentStoryIndex,
		RoomVersion:        state.RoomVersion,
	}
}

func DeckDescriptor(deck dto.DeckDescriptor) protocol.DeckDescriptor {
	return protocol.DeckDescriptor{
		ID:    deck.ID,
		Name:  deck.Name,
		Kind:  protocol.DeckKind(deck.Kind),
		Cards: deck.Cards,
	}
}

func Participants(participants []dto.Participant) []protocol.Participant {
	mapped := make([]protocol.Participant, len(participants))
	for i, participant := range participants {
		mapped[i] = protocol.Participant{
			ID:          participant.ID,
			Name:        participant.Name,
			Vote:        participant.Vote,
			HasVoted:    participant.HasVoted,
			VotedAt:     participant.VotedAt,
			IsSpectator: participant.IsSpectator,
			IsOwner:     participant.IsOwner,
		}
	}
	return mapped
}

func Stories(stories []dto.Story) []protocol.Story {
	mapped := make([]protocol.Story, len(stories))
	for i, story := range stories {
		mapped[i] = protocol.Story{
			ID:                 story.ID,
			Name:               story.Name,
			Result:             story.Result,
			MostAppearingVotes: story.MostAppearingVotes,
			Voted:              story.Voted,
		}
	}
	return mapped
}

func UpdateClientID(message dto.UpdateClientID) protocol.UpdateClientID {
	return protocol.UpdateClientID{
		Type:     protocol.MessageTypeUpdateClientID,
		ClientID: message.ClientID,
	}
}

func Kicked(_ dto.Kicked) protocol.Kicked {
	return protocol.Kicked{
		Type: protocol.MessageTypeKicked,
	}
}

func consensusLevel(value *dto.ConsensusLevel) *protocol.ConsensusLevel {
	if value == nil {
		return nil
	}
	converted := protocol.ConsensusLevel(*value)
	return &converted
}

func ToProtocol(message any) any {
	switch value := message.(type) {
	case dto.RoomState:
		return RoomState(value)
	case *dto.RoomState:
		if value == nil {
			return message
		}
		return RoomState(*value)
	case dto.UpdateClientID:
		return UpdateClientID(value)
	case *dto.UpdateClientID:
		if value == nil {
			return message
		}
		return UpdateClientID(*value)
	case dto.Kicked:
		return Kicked(value)
	case *dto.Kicked:
		if value == nil {
			return message
		}
		return Kicked(*value)
	default:
		return message
	}
}
