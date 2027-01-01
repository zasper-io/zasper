import React, { ReactNode, useRef, useState } from 'react';

import { Icon, IconName } from '@/ide/icons';
import { useDismissOnEscape, useDismissOnPressOutside, useMenuKeys } from '@/ide/overlays';

interface StatusPickerProps {
  /** What the bar shows, which is the current value. */
  label: ReactNode;
  /** Read aloud: the value with what it is a value of. */
  spokenLabel: string;
  /** For a menu whose rows are not one line each, which needs a width of its own. */
  menuClassName?: string;
  children: (close: () => void) => ReactNode;
}

/** A status bar item that is the control for what it shows: pressed, it opens a menu upwards. */
export function StatusPicker({ label, spokenLabel, menuClassName, children }: StatusPickerProps) {
  const [open, setOpen] = useState(false);
  const picker = useRef<HTMLDivElement>(null);

  const close = () => setOpen(false);
  useDismissOnEscape(close, open);
  useDismissOnPressOutside(picker, close, open);
  const menuKeys = useMenuKeys(close);

  return (
    <div className="statusItem statusPicker" ref={picker}>
      <button
        type="button"
        className="statusButton z-tabular"
        aria-label={spokenLabel}
        aria-haspopup="menu"
        aria-expanded={open}
        onClick={() => setOpen(!open)}
      >
        {label}
      </button>
      {open && (
        <div className={`z-overlay z-menu statusMenu ${menuClassName ?? ''}`.trim()}>
          <ul className="z-overlay-list" role="menu" {...menuKeys}>
            {children(close)}
          </ul>
        </div>
      )}
    </div>
  );
}

export function MenuGroup({ label }: { label: string }) {
  return (
    <li className="z-overlay-group z-label" role="presentation">
      {label}
    </li>
  );
}

export function MenuSeparator() {
  return <li className="z-overlay-separator" role="separator" />;
}

interface MenuChoiceProps {
  label: string;
  /** A note after the label, quieter. */
  meta?: string;
  checked: boolean;
  onSelect: () => void;
}

export function MenuChoice({ label, meta, checked, onSelect }: MenuChoiceProps) {
  return (
    <li className={checked ? 'panel-row is-selected' : 'panel-row'} role="none">
      <button
        type="button"
        className="panel-row-name"
        role="menuitemradio"
        aria-checked={checked}
        onClick={onSelect}
      >
        {/* The tick's place is held whether or not there is one, so the names line up. */}
        <span className="menuTick">{checked && <Icon name="check" size={12} />}</span>
        <span className="panel-row-label">{label}</span>
        {/* A flex row draws no gap for it, but the accessible name needs the space. */}
        {meta !== undefined && (
          <>
            {' '}
            <span className="panel-row-meta">{meta}</span>
          </>
        )}
      </button>
    </li>
  );
}

interface MenuActionProps {
  label: string;
  /** Drawn in the tick's place, which a menu of actions has no other use for. */
  icon?: IconName;
  disabled?: boolean;
  onSelect: () => void;
}

export function MenuAction({ label, icon, disabled, onSelect }: MenuActionProps) {
  return (
    <li className="panel-row" role="none">
      <button
        type="button"
        className="panel-row-name"
        role="menuitem"
        disabled={disabled}
        onClick={onSelect}
      >
        <span className="menuTick">{icon !== undefined && <Icon name={icon} size={12} />}</span>
        <span className="panel-row-label">{label}</span>
      </button>
    </li>
  );
}
