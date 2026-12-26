import { gql } from '@apollo/client';

// The presentation data and the names of who may draw, which the Excalidraw whiteboard reads from
// GraphQL; the whiteboard elements and the cursors' places come from bbb-whiteboard-server.

/** The fields of the current page (pres_page_curr) the board uses; the presentation area passes it. */
export interface CurrentPage {
  num: number;
  pageId: string;
  presentationId: string;
  scaledWidth: number;
  scaledHeight: number;
  scaledViewBoxWidth: number;
  scaledViewBoxHeight: number;
  xOffset: number;
  yOffset: number;
  svgUrl: string;
  infiniteWhiteboard: boolean;
  fitToWidth: boolean;
  totalPages: number;
}

export interface Writer {
  userId: string;
  name: string;
  presenter: boolean;
  isModerator: boolean;
}

export interface WritersResponse {
  user_whiteboardWriteAccess: Writer[];
}

export const WRITERS_SUBSCRIPTION = gql`subscription ExcalidrawWritersSubscription {
  user_whiteboardWriteAccess(order_by: { userId: asc }) {
    userId
    name
    presenter
    isModerator
  }
}`;

export interface CursorUser {
  meetingId: string;
  userId: string;
  name: string;
  presenter: boolean;
  isModerator: boolean;
}

export interface CursorUsersResponse {
  user_whiteboardCursorAccess: CursorUser[];
}

export const CURSOR_USERS_SUBSCRIPTION = gql`subscription ExcalidrawCursorUsersSubscription {
  user_whiteboardCursorAccess(order_by: { userId: asc }) {
    meetingId
    userId
    name
    presenter
    isModerator
  }
}`;
