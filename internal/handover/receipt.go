package handover

import (
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"coldchain/internal/cargo"
)

// BatchReceipts builds the receipts of a batch handover in the order the
// cargo arrived at the gate.
func BatchReceipts(manifest []cargo.Cargo, handedOverIDs []string, handoverID, taskID string, signedAt time.Time) []Receipt {
	receipts := make([]Receipt, 0, len(handedOverIDs))
	seq := 1
	for _, id := range handedOverIDs {
		receipts = append(receipts, Receipt{
			ID:         uuid.NewString(),
			HandoverID: handoverID,
			CargoID:    id,
			TaskID:     taskID,
			SignedAt:   signedAt,
			Seq:        seq,
		})
		seq++
	}
	return receipts
}

// PersistReceipts writes every receipt of a batch handover.
func (c *Confirmer) PersistReceipts(receipts []Receipt) error {
	for _, receipt := range receipts {
		if err := c.root.WriteJSON(filepath.Join("receipts", receipt.ID+".json"), receipt); err != nil {
			return err
		}
	}
	return nil
}
