package beacon

import (
	"context"
	"errors"
	"fmt"
	"time"

	eth2client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	v1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

func (n *node) ensureBeaconSubscription(ctx context.Context) error {
	subscribed := make(map[string]bool)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second * 2):
			if len(n.options.BeaconSubscription.Topics) == 0 {
				continue
			}

			if n.client == nil {
				continue
			}

			if !n.options.BeaconSubscription.Enabled {
				continue
			}

			if err := n.subscribeToBeaconEvents(ctx, subscribed); err != nil {
				n.log.WithError(err).Error("Failed to subscribe to beacon")

				continue
			}

			if allTopicsSubscribed(n.options.BeaconSubscription.Topics, subscribed) {
				return nil
			}
		}
	}
}

func allTopicsSubscribed(topics EventTopics, subscribed map[string]bool) bool {
	for _, topic := range topics {
		if !subscribed[topic] {
			return false
		}
	}

	return true
}

// subscribeToBeaconEvents subscribes to any topic in the configured topic
// list that isn't already marked as subscribed in the subscribed map. A
// topic that fails to subscribe (for example, one the client doesn't
// support) is logged and skipped rather than aborting the remaining
// topics, and a topic that already subscribed successfully on a previous
// call is never subscribed again.
func (n *node) subscribeToBeaconEvents(ctx context.Context, subscribed map[string]bool) error {
	provider, isProvider := n.client.(eth2client.EventsProvider)
	if !isProvider {
		return errors.New("client does not implement eth2client.Subscriptions")
	}

	topics := n.options.BeaconSubscription.Topics
	n.log.WithField("topics", topics).Info("Subscribing to events upstream")

	for _, topic := range topics {
		if subscribed[topic] {
			continue
		}

		n.log.WithField("topic", topic).Info("Subscribing to event")

		if err := provider.Events(ctx, &api.EventsOpts{
			Topics: []string{topic},
			Handler: func(event *v1.Event) {
				n.lastEventTimeMu.Lock()
				n.lastEventTime = time.Now()
				n.lastEventTimeMu.Unlock()

				if err := n.handleEvent(ctx, event); err != nil {
					n.log.Errorf("Failed to handle event: %v", err)
				}
			},
		}); err != nil {
			n.log.WithError(err).WithField("topic", topic).Error("Failed to subscribe to event topic, skipping")

			continue
		}

		subscribed[topic] = true
	}

	return nil
}

func (n *node) handleEvent(ctx context.Context, event *v1.Event) error {
	n.publishEvent(ctx, event)

	switch event.Topic {
	case topicSingleAttestation:
		return n.handleSingleAttestation(ctx, event)
	case topicAttestation:
		return n.handleAttestation(ctx, event)
	case topicBlock:
		return n.handleBlock(ctx, event)
	case topicBlockGossip:
		return n.handleBlockGossip(ctx, event)
	case topicChainReorg:
		return n.handleChainReorg(ctx, event)
	case topicFinalizedCheckpoint:
		return n.handleFinalizedCheckpoint(ctx, event)
	case topicHead:
		return n.handleHead(ctx, event)
	case topicHeadV2:
		return n.handleHeadV2(ctx, event)
	case topicVoluntaryExit:
		return n.handleVoluntaryExit(ctx, event)
	case topicContributionAndProof:
		return n.handleContributionAndProof(ctx, event)
	case topicBlobSidecar:
		return n.handleBlobSidecar(ctx, event)
	case topicDataColumnSidecar:
		return n.handleDataColumnSidecar(ctx, event)
	case topicFastConfirmation:
		return n.handleFastConfirmation(ctx, event)
	case topicExecutionPayload:
		return n.handleExecutionPayload(ctx, event)
	case topicExecutionPayloadGossip:
		return n.handleExecutionPayloadGossip(ctx, event)
	case topicExecutionPayloadAvailable:
		return n.handleExecutionPayloadAvailable(ctx, event)
	case topicExecutionPayloadBid:
		return n.handleExecutionPayloadBid(ctx, event)
	case topicPayloadAttestationMessage:
		return n.handlePayloadAttestationMessage(ctx, event)
	case topicProposerPreferences:
		return n.handleProposerPreferences(ctx, event)

	default:
		return fmt.Errorf("unknown event topic %s", event.Topic)
	}
}

func (n *node) handleAttestation(ctx context.Context, event *v1.Event) error {
	attestation, valid := event.Data.(*spec.VersionedAttestation)
	if !valid {
		return errors.New("invalid attestation event")
	}

	n.publishAttestation(ctx, attestation)

	return nil
}

func (n *node) handleSingleAttestation(ctx context.Context, event *v1.Event) error {
	singleAttestation, valid := event.Data.(*electra.SingleAttestation)
	if !valid {
		return errors.New("invalid single attestation event")
	}

	n.publishSingleAttestation(ctx, singleAttestation)

	return nil
}

func (n *node) handleBlock(ctx context.Context, event *v1.Event) error {
	block, valid := event.Data.(*v1.BlockEvent)
	if !valid {
		return errors.New("invalid block event")
	}

	n.publishBlock(ctx, block)

	return nil
}

func (n *node) handleBlockGossip(ctx context.Context, event *v1.Event) error {
	blockGossip, valid := event.Data.(*v1.BlockGossipEvent)
	if !valid {
		return errors.New("invalid block gossip event")
	}

	n.publishBlockGossip(ctx, blockGossip)

	return nil
}

func (n *node) handleFastConfirmation(ctx context.Context, event *v1.Event) error {
	fastConfirmation, valid := event.Data.(*v1.FastConfirmationEvent)
	if !valid {
		return errors.New("invalid fast confirmation event")
	}

	n.publishFastConfirmation(ctx, fastConfirmation)

	return nil
}

func (n *node) handleChainReorg(ctx context.Context, event *v1.Event) error {
	chainReorg, valid := event.Data.(*v1.ChainReorgEvent)
	if !valid {
		return errors.New("invalid chain reorg event")
	}

	n.publishChainReOrg(ctx, chainReorg)

	return nil
}

func (n *node) handleFinalizedCheckpoint(ctx context.Context, event *v1.Event) error {
	checkpoint, valid := event.Data.(*v1.FinalizedCheckpointEvent)
	if !valid {
		return errors.New("invalid checkpoint event")
	}

	n.publishFinalizedCheckpoint(ctx, checkpoint)

	return nil
}

func (n *node) handleHeadV2(ctx context.Context, event *v1.Event) error {
	head, valid := event.Data.(*v1.HeadEventV2)
	if !valid {
		return errors.New("invalid head_v2 event")
	}

	n.publishHeadV2(ctx, head)

	return nil
}

func (n *node) handleHead(ctx context.Context, event *v1.Event) error {
	head, valid := event.Data.(*v1.HeadEvent)
	if !valid {
		return errors.New("invalid head event")
	}

	n.publishHead(ctx, head)

	return nil
}

func (n *node) handleVoluntaryExit(ctx context.Context, event *v1.Event) error {
	exit, valid := event.Data.(*phase0.SignedVoluntaryExit)
	if !valid {
		return errors.New("invalid voluntary exit event")
	}

	n.publishVoluntaryExit(ctx, exit)

	return nil
}

func (n *node) handleContributionAndProof(ctx context.Context, event *v1.Event) error {
	contributionAndProof, valid := event.Data.(*altair.SignedContributionAndProof)
	if !valid {
		return errors.New("invalid contribution and proof event")
	}

	n.publishContributionAndProof(ctx, contributionAndProof)

	return nil
}

func (n *node) handleBlobSidecar(ctx context.Context, event *v1.Event) error {
	blobSidecar, valid := event.Data.(*v1.BlobSidecarEvent)
	if !valid {
		return errors.New("invalid blob sidecar event")
	}

	n.publishBlobSidecar(ctx, blobSidecar)

	return nil
}

func (n *node) handleDataColumnSidecar(ctx context.Context, event *v1.Event) error {
	dataColumnSidecar, valid := event.Data.(*v1.DataColumnSidecarEvent)
	if !valid {
		return errors.New("invalid data column sidecar event")
	}

	n.publishDataColumnSidecar(ctx, dataColumnSidecar)

	return nil
}

func (n *node) handleExecutionPayload(ctx context.Context, event *v1.Event) error {
	ev, valid := event.Data.(*v1.ExecutionPayloadEvent)
	if !valid {
		return errors.New("invalid execution payload event")
	}

	n.publishExecutionPayload(ctx, ev)

	return nil
}

func (n *node) handleExecutionPayloadGossip(ctx context.Context, event *v1.Event) error {
	ev, valid := event.Data.(*v1.ExecutionPayloadEvent)
	if !valid {
		return errors.New("invalid execution payload gossip event")
	}

	n.publishExecutionPayloadGossip(ctx, ev)

	return nil
}

func (n *node) handleExecutionPayloadAvailable(ctx context.Context, event *v1.Event) error {
	available, valid := event.Data.(*v1.ExecutionPayloadAvailableEvent)
	if !valid {
		return errors.New("invalid execution payload available event")
	}

	n.publishExecutionPayloadAvailable(ctx, available)

	return nil
}

func (n *node) handleExecutionPayloadBid(ctx context.Context, event *v1.Event) error {
	bid, valid := event.Data.(*gloas.SignedExecutionPayloadBid)
	if !valid {
		return errors.New("invalid execution payload bid event")
	}

	n.publishExecutionPayloadBid(ctx, bid)

	return nil
}

func (n *node) handlePayloadAttestationMessage(ctx context.Context, event *v1.Event) error {
	message, valid := event.Data.(*gloas.PayloadAttestationMessage)
	if !valid {
		return errors.New("invalid payload attestation message event")
	}

	n.publishPayloadAttestationMessage(ctx, message)

	return nil
}

func (n *node) handleProposerPreferences(ctx context.Context, event *v1.Event) error {
	prefs, valid := event.Data.(*gloas.SignedProposerPreferences)
	if !valid {
		return errors.New("invalid proposer preferences event")
	}

	n.publishProposerPreferences(ctx, prefs)

	return nil
}
