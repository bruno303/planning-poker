package dto

import (
	"slices"
	"strings"
	"time"

	"planning-poker/internal/domain/entity"

	"github.com/samber/lo"
)

type ConsensusLevel string

type DeckDescriptor struct {
	ID    string
	Name  string
	Kind  entity.DeckKind
	Cards []string
}

type Participant struct {
	ID          string
	Name        string
	Vote        *string
	HasVoted    bool
	VotedAt     *time.Time
	IsSpectator bool
	IsOwner     bool
}

type Story struct {
	ID                 string
	Name               string
	Result             *float32
	MostAppearingVotes []string
	Voted              bool
}

type RoomState struct {
	StartedAt          *time.Time
	Deck               DeckDescriptor
	CurrentStory       string
	Reveal             bool
	Participants       []Participant
	Result             *float32
	MostAppearingVotes []string
	Consensus          *ConsensusLevel
	LowestVote         *string
	HighestVote        *string
	VoteRange          *int
	VoteSpread         *int
	SpecialVoteCount   *int
	BacklogMode        *bool
	Stories            []Story
	CurrentStoryIndex  *int
	RoomVersion        uint64
}

type UpdateClientID struct {
	ClientID string
}

type Kicked struct{}

func NewRoomStateCommand(room *entity.Room) RoomState {
	deck := room.Deck()
	return RoomState{
		StartedAt: entity.OptionalUTCTime(room.StartedAt()),
		Deck: DeckDescriptor{
			ID:    deck.ID,
			Name:  deck.Name,
			Kind:  deck.Kind,
			Cards: deck.Cards,
		},
		CurrentStory:       room.EffectiveCurrentStory(),
		Reveal:             room.Reveal,
		Participants:       MapToParticipants(room.Clients.Values()),
		Result:             room.Result,
		MostAppearingVotes: room.MostAppearingVotes,
		Consensus:          optionalConsensus(room.Consensus),
		LowestVote:         room.LowestVote,
		HighestVote:        room.HighestVote,
		VoteRange:          room.VoteRange,
		VoteSpread:         room.VoteSpread,
		SpecialVoteCount:   optionalInt(room.SpecialVoteCount),
		BacklogMode:        lo.ToPtr(room.BacklogMode),
		Stories:            mapStories(room.Stories),
		CurrentStoryIndex:  lo.ToPtr(room.CurrentStoryIndex),
		RoomVersion:        room.RoomVersion.Uint64(),
	}
}

func NewUpdateClientIDCommand(clientID string) UpdateClientID {
	return UpdateClientID{
		ClientID: clientID,
	}
}

func NewKickNotification() Kicked {
	return Kicked{}
}

func optionalConsensus(consensus string) *ConsensusLevel {
	if consensus == "" {
		return nil
	}
	return lo.ToPtr(ConsensusLevel(consensus))
}

func optionalInt(value int) *int {
	if value == 0 {
		return nil
	}
	return lo.ToPtr(value)
}

func mapStories(stories []entity.Story) []Story {
	mapped := make([]Story, len(stories))
	for i, s := range stories {
		mapped[i] = Story{
			ID:                 string(s.ID),
			Name:               s.Name,
			Result:             s.Result,
			MostAppearingVotes: s.MostAppearingVotes,
			Voted:              s.Voted,
		}
	}
	return mapped
}

func MapToParticipants(clients []*entity.Client) []Participant {
	clients = slices.Clone(clients)
	slices.SortFunc(clients, func(a, b *entity.Client) int {
		return strings.Compare(a.Name, b.Name)
	})

	participants := make([]Participant, len(clients))
	for i, client := range clients {
		participants[i] = Participant{
			ID:          string(client.ID),
			Name:        client.Name,
			Vote:        client.CurrentVote.Ptr(),
			HasVoted:    client.HasVoted,
			VotedAt:     entity.OptionalUTCTimePtr(client.VotedAt),
			IsSpectator: client.IsSpectator,
			IsOwner:     client.IsOwner,
		}
	}
	return participants
}
