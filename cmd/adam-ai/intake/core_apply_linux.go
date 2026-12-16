package intake

import (
	"errors"
	"fmt"
	"slices"

	"github.com/gentleman-programming/gentle-ai/v5/internal/pipeline"
)

func (s Site) executeCore(p CorePlan) error {
	dirs := make(map[string]node)
	var paths []string
	all := append(slices.Clone(p.resources), p.publicRoles...)
	for _, part := range all {
		for _, path := range part.dirs {
			n := part.nodes[path]
			if known, ok := dirs[path]; ok {
				if known != n {
					return errors.New("Core directory changed while planning; review a new plan")
				}
				continue
			}
			dirs[path] = n
			paths = append(paths, path)
		}
	}

	var tx pipeline.StagePlan
	owned := map[string]identity{}
	scheduleWithdrawal := func(part Plan) {
		selected := s
		selected.resource = part.resource
		snapshot, withdraw := selected.coreWithdrawal(part, dirs)
		tx.Prepare = append(tx.Prepare, snapshot)
		tx.Apply = append(tx.Apply, withdraw)
		if p.remove {
			for path, id := range part.managed.Directories {
				if dirs[path].ID == id {
					owned[path] = id
				}
			}
		}
	}
	if p.remove {
		for _, part := range slices.Backward(all) {
			if part.managed != nil {
				scheduleWithdrawal(part)
			}
		}
	} else {
		publicRecords := make(map[string]*record, len(p.publicRoles))
		for _, old := range p.publicRoles {
			if old.managed != nil {
				publicRecords[old.resource.id] = old.managed
			}
		}
		scheduled := map[string]bool{}
		for _, part := range p.resources {
			if part.managed != nil && !part.migrating {
				continue
			}
			selected := s
			selected.resource, selected.model, selected.config = part.resource, part.model, p.config
			if part.resource.documentBinding {
				selected.config = CoreConfig{Document: part.document}
			}
			prior := publicRecords[part.resource.id]
			if part.migrating {
				prior = part.managed
				scheduleWithdrawal(part)
			}
			tx.Apply = append(tx.Apply, selected.installSteps(part, dirs, scheduled, part.resource.id+": ", prior)...)
		}
		// The private definitions and receipts have separate paths. A write
		// failure there has no reason to disturb either public generation.
		for _, old := range p.publicRoles {
			if old.managed != nil {
				scheduleWithdrawal(old)
			}
		}
	}
	tx.Apply = append(tx.Apply, operation{"verify Core bundle", func() error {
		now, err := s.PreviewCore(p.config, p.remove)
		if err != nil {
			return err
		}
		if now.Conflict != "" {
			return errors.New(now.Conflict)
		}
		if p.remove && (now.Present || now.Managed) || !p.remove && !now.Verified {
			return errors.New("Core verification did not match the approved result")
		}
		return nil
	}, nil})
	o := pipeline.NewOrchestrator(pipeline.DefaultRollbackPolicy())
	defer o.Finish()
	if result := o.Execute(tx); result.Err != nil {
		return result.Err
	}
	// No directory is removed before every withdrawal has verified. Shared
	// directories survive, using the same identity/emptiness rules as U3.
	return cleanupDirectories(paths, dirs, owned)
}

func backupCoreFile(path string, want node, dirs map[string]node) ([]byte, error) {
	n, data, err := inspectPlanned(path, true, dirs)
	if err != nil {
		return nil, err
	}
	if n != want {
		return nil, fmt.Errorf("backup no longer matches the approved resource: %s", path)
	}
	return data, nil
}

func (s Site) coreWithdrawal(p Plan, dirs map[string]node) (operation, operation) {
	file, receipt := s.target(), s.receipt()
	fileNode, receiptNode := p.nodes[file], p.nodes[receipt]
	var fileBytes, receiptBytes []byte
	backup := operation{"back up " + p.resource.id, func() error {
		var err error
		fileBytes, err = backupCoreFile(file, fileNode, dirs)
		if err != nil {
			return err
		}
		receiptBytes, err = backupCoreFile(receipt, receiptNode, dirs)
		return err
	}, nil}

	withdraw := func(path string, n node) error {
		if s.beforeCoreWithdraw != nil {
			if err := s.beforeCoreWithdraw(path); err != nil {
				return err
			}
		}
		return discard(path, n, false, dirs)
	}
	restoreReceipt := func() error {
		_, err := s.create(receipt, receiptBytes, dirs)
		return err
	}
	apply := operation{"withdraw " + p.resource.id, func() error {
		// If withdrawal of the target fails, compensate this step here:
		// the pipeline compensates only steps that returned success.
		if err := withdraw(receipt, receiptNode); err != nil {
			return err
		}
		if fileNode.exists() {
			if err := withdraw(file, fileNode); err != nil {
				return errors.Join(err, restoreReceipt())
			}
		}
		return nil
	}, func() error {
		if !fileNode.exists() {
			return restoreReceipt()
		}
		restored, err := s.create(file, fileBytes, dirs)
		if err != nil {
			return err
		}
		// Restoration uses a fresh inode. Rebind only a receipt already
		// verified by Preview, and only to the exact read-back snapshot.
		record := *p.managed
		record.File = restored
		_, err = s.writeRecord(record, dirs)
		return err
	}}
	return backup, apply
}
