import React, {
  forwardRef, useImperativeHandle, useLayoutEffect, useRef, useState,
} from 'react';
import type { CursorMove } from '../sync/client';
import Styled from './styles';

export interface CursorItem {
  userId: string;
  name: string;
  color: string;
}

export interface CursorsHandle {
  setCamera: (x: number, y: number, z: number) => void;
  /** Cursors that moved or left; `full`: the ones not named are gone. */
  move: (moves: readonly CursorMove[], full: boolean) => void;
}

const place = (at: { x: number; y: number }) => `translate(${at.x}px, ${at.y}px)`;

/**
 * Other users' cursors over the board, in BBB's colors (presenter red, other writers green), at
 * their scene positions. Drawn here rather than as Excalidraw collaborators, whose color comes
 * from a hash of the user id. A move changes only the transform of its element; React renders when a
 * cursor comes or goes.
 */
const RemoteCursors = forwardRef<CursorsHandle, {
  cursors: CursorItem[];
  /** How often a moving cursor comes, about: each move is animated for that long. */
  intervalMs: number;
}>(({ cursors, intervalMs }, ref) => {
  const layerRef = useRef<HTMLDivElement>(null);
  const placesRef = useRef(new Map<string, { x: number; y: number }>());
  const nodesRef = useRef(new Map<string, HTMLDivElement>());
  // Counts the changes of who has a place.
  const [, setPresence] = useState(0);

  useImperativeHandle(ref, () => ({
    setCamera: (x: number, y: number, z: number) => {
      const layer = layerRef.current;
      if (!layer) return;
      layer.style.transform = `scale(${z}) translate(${x}px, ${y}px)`;
      layer.style.setProperty('--wb-inverse-zoom', String(1 / z));
    },
    move: (moves, full) => {
      const places = placesRef.current;
      const before = full ? new Set(places.keys()) : null;
      let changed = false;
      moves.forEach(({ userId, at }) => {
        if (!at) {
          changed = places.delete(userId) || changed;
          return;
        }
        before?.delete(userId);
        changed = changed || !places.has(userId);
        places.set(userId, at);
        const node = nodesRef.current.get(userId);
        if (node) node.style.transform = place(at);
      });
      before?.forEach((userId) => { changed = places.delete(userId) || changed; });
      if (changed) setPresence((n) => n + 1);
    },
  }), []);

  // A cursor just added is put in its place before it is painted (nothing to move from yet).
  useLayoutEffect(() => {
    nodesRef.current.forEach((node, userId) => {
      const at = placesRef.current.get(userId);
      const target = node;
      if (at && !target.style.transform) target.style.transform = place(at);
    });
  });

  return (
    <Styled.Viewport aria-hidden>
      <Styled.Layer ref={layerRef} style={{ '--wb-cursor-interval': `${intervalMs}ms` } as React.CSSProperties}>
        {cursors.filter((cursor) => placesRef.current.has(cursor.userId)).map((cursor) => (
          <Styled.Cursor
            key={cursor.userId}
            ref={(node: HTMLDivElement | null) => {
              if (node) nodesRef.current.set(cursor.userId, node);
              else nodesRef.current.delete(cursor.userId);
            }}
            data-test="wbRemoteCursor"
            data-user-id={cursor.userId}
          >
            <Styled.Pointer>
              <svg width="16" height="16" viewBox="0 0 16 16">
                <path d="M1 1l5.5 13 2-5.5 5.5-2z" fill={cursor.color} stroke="#fff" strokeWidth="1" />
              </svg>
              <Styled.Name style={{ background: cursor.color }}>{cursor.name}</Styled.Name>
            </Styled.Pointer>
          </Styled.Cursor>
        ))}
      </Styled.Layer>
    </Styled.Viewport>
  );
});

export default RemoteCursors;
