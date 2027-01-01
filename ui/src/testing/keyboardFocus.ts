import { act, fireEvent } from '@testing-library/react';

/**
 * Focus an element as the keyboard would, so it matches `:focus-visible`. jsdom decides that from the
 * last key or mouse event it saw, and remembers the last element it answered yes for even after an
 * earlier test removed it: a Tab pressed on the body then reads as a return to that element, so it is
 * pressed on the root. It also keeps an earlier answer until an attribute changes, hence the toggle.
 */
export function keyboardFocus(element: HTMLElement) {
  element.toggleAttribute('data-keyboard-focus');
  element.toggleAttribute('data-keyboard-focus');
  fireEvent.keyDown(document.documentElement, { key: 'Tab' });
  act(() => element.focus());
}
