import { useEffect, useMemo, useRef } from 'react';
import type { CursorsHandle } from '../cursors/component';
import type { CurrentPage } from '../queries';
import { MIN_SEND_INTERVAL_MS, SEND_EARLY_MS } from '../sync/client';
import type { CursorMove, WhiteboardSyncClient } from '../sync/client';

export interface Cursors {
  /** Where this user points on a page (scene units); sent at most once per interval. */
  publish(pageId: string, x: number, y: number): void;
  /** A part of this user's stroke is about to go out: the cursor goes with it. */
  sendWithStroke(): void;
  /** This user's pointer left the board. */
  leave(): void;
  /** Cursors of others from the socket. */
  onCursors(pageId: string, moves: CursorMove[], full: boolean): void;
}

/** How long past its interval a cursor waits for the stroke it draws, or for a newer place: half a frame. */
const SEND_LATE_MS = 8;

/**
 * Last call wins, at most one call per `interval()` ms, and the last one is never lost. A call around
 * the interval goes at once. After `flush` (a stroke went out) the calls wait for the next one, so
 * the cursor and the stroke leave together; without one they go a little later on their own.
 */
function throttleLatest<A extends unknown[]>(fn: (...args: A) => void, interval: () => number) {
  let last = 0;
  let flushedAt = 0;
  let timer: ReturnType<typeof setTimeout> | null = null;
  let pending: A | null = null;
  const run = () => {
    if (timer) clearTimeout(timer);
    timer = null;
    if (!pending) return;
    const args = pending;
    pending = null;
    last = Date.now();
    fn(...args);
  };
  const throttled = (...args: A) => {
    pending = args;
    const now = Date.now();
    const late = interval() + SEND_LATE_MS;
    if (now - last >= interval() - SEND_EARLY_MS && now - flushedAt >= late) run();
    // Bounded: a clock set back must not hold the cursor for long.
    else if (!timer) timer = setTimeout(run, Math.min(late, Math.max(0, last + late - now)));
  };
  throttled.flush = () => {
    flushedAt = Date.now();
    run();
  };
  throttled.cancel = () => {
    if (timer) clearTimeout(timer);
    timer = null;
    pending = null;
  };
  return throttled;
}

/**
 * The cursors, both ways, over the whiteboard's socket. The places of others go straight to the
 * layer that draws them: a move renders nothing in React.
 */
export default function useCursors(o: {
  client(): WhiteboardSyncClient | null;
  pages: { shown(): CurrentPage | null };
  layer: { readonly current: CursorsHandle | null };
  intervalMs: number;
}): Cursors {
  const {
    client, pages, layer, intervalMs,
  } = o;
  /** The page others may be seeing this user's cursor on. */
  const onPageRef = useRef<string | null>(null);
  /** The places of others per page: a page is followed a little before it is shown. */
  const placesRef = useRef(new Map<string, Map<string, CursorMove>>());

  const send = useMemo(() => throttleLatest((pageId: string, x: number, y: number) => {
    onPageRef.current = pageId;
    client()?.cursor(pageId, { x, y });
  }, () => Math.max(intervalMs, client()?.tickMs ?? 0, MIN_SEND_INTERVAL_MS)), []);
  const leave = () => {
    send.cancel();
    const pageId = onPageRef.current;
    onPageRef.current = null;
    if (pageId) client()?.cursor(pageId, null);
  };

  const shownId = pages.shown()?.pageId;
  useEffect(() => {
    layer.current?.move([...(shownId && placesRef.current.get(shownId)?.values()) || []], true);
    return () => leave();
  }, [shownId]);
  useEffect(() => {
    const onVisibility = () => { if (document.visibilityState !== 'visible') leave(); };
    document.addEventListener('visibilitychange', onVisibility);
    return () => document.removeEventListener('visibilitychange', onVisibility);
  }, []);

  return {
    publish: send,
    sendWithStroke: send.flush,
    leave,
    onCursors: (pageId, moves, full) => {
      const places = (!full && placesRef.current.get(pageId)) || new Map<string, CursorMove>();
      moves.forEach((move) => {
        if (move.at) places.set(move.userId, move);
        else places.delete(move.userId);
      });
      if (places.size) placesRef.current.set(pageId, places);
      else placesRef.current.delete(pageId);
      if (pageId === pages.shown()?.pageId) layer.current?.move(moves, full);
    },
  };
}
