// What a row can say about its entry beyond the name: the size, dates and writability the listing
// already carries.

import { ContentEntry } from '@/api';

const UNITS = ['B', 'kB', 'MB', 'GB', 'TB'];

/** Bytes as something short enough for a tooltip: `0 B`, `940 B`, `1.2 kB`, `15 MB`. */
export function formatSize(bytes: number): string {
  let size = bytes;
  let unit = 0;
  while (size >= 1000 && unit < UNITS.length - 1) {
    size /= 1000;
    unit += 1;
  }

  // One decimal below ten, none above: `1.2 MB` is worth reading, `15.3 MB` is noise.
  const rounded = unit === 0 || size >= 10 ? Math.round(size) : Math.round(size * 10) / 10;
  return `${rounded} ${UNITS[unit]}`;
}

/** A timestamp in the reader's own locale, or '' when the server sent nothing usable. */
export function formatWhen(iso: string | undefined): string {
  if (iso === undefined || iso === '') {
    return '';
  }
  const when = new Date(iso);
  return Number.isNaN(when.getTime()) ? '' : when.toLocaleString();
}

/**
 * How long the pointer has to be still on a row before it is asking about it.
 *
 * Five times the app's own delay, and it is the list that earns it: the tree is the one surface a
 * pointer crosses on the way somewhere, and the box it opens covers the rows it was crossing to. With
 * `stillness` this is two seconds of not moving, which is nobody passing through — so the box only
 * arrives for someone who has stopped and stayed, and never while the tree is being scanned.
 */
export const ROW_TOOLTIP_DELAY_MS = 2000;

/** The row's tooltip: the full path, and whatever else is known about the entry. */
export function describeEntry(entry: ContentEntry): string {
  return [entry.path, ...entryFacts(entry, true)].join(' · ');
}

/**
 * What a screen reader is told after the row's name: the tooltip without the path, which the tree
 * already says by where the row is, and without read-only, which the lock's own name says.
 */
export function entryDescription(entry: ContentEntry): string {
  return entryFacts(entry, false).join(' · ');
}

function entryFacts(entry: ContentEntry, readOnly: boolean): string[] {
  const parts: string[] = [];

  if (entry.link !== undefined) {
    parts.push(`link to ${entry.link}`);
  }
  // A directory's size is the size of the directory itself, which means nothing to a reader.
  if (entry.type !== 'directory' && entry.size !== undefined) {
    parts.push(formatSize(entry.size));
  }
  const modified = formatWhen(entry.last_modified);
  if (modified !== '') {
    parts.push(`modified ${modified}`);
  }
  if (readOnly && entry.writable === false) {
    parts.push('read-only');
  }
  if (entry.ignored === true) {
    parts.push('ignored by git');
  }
  return parts;
}

/**
 * The state a row wears: which tab is in front, what the next action applies to, and whether git
 * would ignore the entry. Read-only is not among them — the lock glyph on the row says that, and
 * saying it twice is two things to keep in step.
 */
export function rowClassName(entry: ContentEntry, isActive: boolean, isSelected = false): string {
  return [
    isActive ? 'active' : '',
    isSelected ? 'is-selected' : '',
    entry.ignored === true ? 'is-ignored' : '',
  ]
    .filter((name) => name !== '')
    .join(' ');
}
