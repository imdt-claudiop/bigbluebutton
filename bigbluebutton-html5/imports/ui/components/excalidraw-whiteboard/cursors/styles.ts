import styled from 'styled-components';

const Viewport = styled.div`
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
  z-index: 2;
`;

const Layer = styled.div`
  position: absolute;
  left: 0;
  top: 0;
  width: 0;
  height: 0;
  transform-origin: 0 0;
`;

// Moved with a transform, which the browser composites without a layout.
const Cursor = styled.div`
  position: absolute;
  left: 0;
  top: 0;
  transition: transform var(--wb-cursor-interval, 33ms) linear;
`;

// Constant on-screen size whatever the zoom: the layer is scaled, each cursor scales back.
const Pointer = styled.div`
  display: flex;
  align-items: flex-start;
  transform: scale(var(--wb-inverse-zoom, 1));
  transform-origin: 0 0;
`;

const Name = styled.span`
  margin: 12px 0 0 -2px;
  padding: 1px 6px;
  border-radius: 4px;
  color: #fff;
  font-size: 12px;
  white-space: nowrap;
`;

export default {
  Viewport,
  Layer,
  Cursor,
  Pointer,
  Name,
};
