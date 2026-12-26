// Whose cursors the Excalidraw whiteboard shows, and in which color, with the BBB cursor visibility
// rules. Where each one is comes apart (sync/client.ts onCursors). Pure: no DOM, no Excalidraw.

export const PRESENTER_CURSOR = '#FF0000';
export const WRITER_CURSOR = '#70DB70';

export interface CursorInput {
  userId: string;
  name: string;
  presenter: boolean;
  isModerator: boolean;
}

export interface VisibleCursor {
  userId: string;
  name: string;
  color: string;
}

export interface CursorRules {
  /** The watching user. */
  userId: string;
  writerIds: readonly string[];
  hideViewersCursor: boolean;
  isPresenter: boolean;
  isMultiUserActive: boolean;
}

/** The users whose cursor to show, in the order given, with the presenter red and the writers green. */
export function visibleCursors(cursors: readonly CursorInput[], rules: CursorRules): VisibleCursor[] {
  const {
    userId, hideViewersCursor, isPresenter, isMultiUserActive,
  } = rules;
  const writerIds = new Set(rules.writerIds);
  return cursors
    .filter((c) => c.userId !== userId)
    .filter((c) => !(hideViewersCursor && !c.isModerator && !isPresenter))
    .filter((c) => c.presenter || (isMultiUserActive && writerIds.has(c.userId)))
    .map((c) => ({
      userId: c.userId,
      name: c.name,
      color: c.presenter ? PRESENTER_CURSOR : WRITER_CURSOR,
    }));
}
