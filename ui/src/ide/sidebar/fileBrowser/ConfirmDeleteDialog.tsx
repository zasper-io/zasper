import ConfirmDialog, { summariseNames } from '@/ide/ConfirmDialog';

interface ConfirmDeleteDialogProps {
  /** Everything about to go: one name, or several when a selection is being deleted. */
  names: string[];
  isFolder: boolean;
  /** A link to a folder, whose delete removes the link and leaves the folder. */
  isLink?: boolean;
  deleting: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

/** Asked before anything is deleted from the file browser: there is no undo and no trash. */
export default function ConfirmDeleteDialog(props: ConfirmDeleteDialogProps) {
  const { names, isFolder, isLink = false, deleting } = props;
  const several = names.length > 1;
  const one = isLink ? 'link' : isFolder ? 'folder' : 'file';

  return (
    <ConfirmDialog
      title={several ? 'Delete items' : `Delete ${one}`}
      confirmLabel="Delete"
      busyLabel="Deleting…"
      busy={deleting}
      onConfirm={props.onConfirm}
      onCancel={props.onCancel}
    >
      <div className="update-kernel-popup">
        {several ? (
          <p>
            Delete <strong>{names.length} items</strong>? Folders take everything inside them.
            <br />
            {summariseNames(names)}
            <br />
            This cannot be undone.
          </p>
        ) : (
          <p>
            Delete <strong>{names[0]}</strong>
            {isFolder && !isLink ? ' and everything inside it' : ''}?
            <br />
            {isLink
              ? 'Only the link goes; the folder it points to stays.'
              : 'This cannot be undone.'}
          </p>
        )}
      </div>
    </ConfirmDialog>
  );
}
