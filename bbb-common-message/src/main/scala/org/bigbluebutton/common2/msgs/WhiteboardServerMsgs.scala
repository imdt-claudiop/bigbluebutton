package org.bigbluebutton.common2.msgs

// Messages between akka-apps and bbb-whiteboard-server, the element sync service of the
// Excalidraw whiteboard.

trait WhiteboardServerStandardMsg extends BbbCoreMsg {
  def header: BbbCoreHeaderWithMeetingId
}

// bbb-whiteboard-server -> apps: who may draw in this meeting, asked when a board is loaded
object WhiteboardAccessSnapshotReqMsg { val NAME = "WhiteboardAccessSnapshotReqMsg" }
case class WhiteboardAccessSnapshotReqMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardAccessSnapshotReqMsgBody) extends WhiteboardServerStandardMsg
case class WhiteboardAccessSnapshotReqMsgBody(requestId: String)

// apps -> bbb-whiteboard-server. `whiteboardEngine` is always "excalidraw": bbb-whiteboard-server
// refuses to load a board for any other value, so the field stays on the wire.
object WhiteboardAccessSnapshotRespMsg { val NAME = "WhiteboardAccessSnapshotRespMsg" }
case class WhiteboardAccessSnapshotRespMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardAccessSnapshotRespMsgBody) extends BbbCoreMsg
case class WhiteboardAccessSnapshotRespMsgBody(
    requestId:                  String,
    whiteboardEngine:           String,
    users:                      Vector[WhiteboardAccessUserVO],
    hideViewersAnnotation:      Boolean,
    hideViewersCursor:          Boolean,
    multiUserWhiteboardEnabled: Boolean,
    recorded:                   Boolean
)
case class WhiteboardAccessUserVO(userId: String, role: String, presenter: Boolean, whiteboardWriteAccess: Boolean, locked: Boolean)

// bbb-whiteboard-server -> apps: elements accepted in one commit, full elements (recorded from Phase 6 on)
object WhiteboardElementsCommittedEvtMsg { val NAME = "WhiteboardElementsCommittedEvtMsg" }
case class WhiteboardElementsCommittedEvtMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardElementsCommittedEvtMsgBody) extends WhiteboardServerStandardMsg
case class WhiteboardElementsCommittedEvtMsgBody(pageId: String, userId: String, seq: Long, elements: Vector[Map[String, Any]])

// apps -> recorder: the same commit with the presentation and position of its page when akka-apps
// applied it. Page ids are opaque, so the recording takes the position from pageRefs (empty when
// the page is not a page of the meeting any more).
object WhiteboardElementsCommittedRecordMsg { val NAME = "WhiteboardElementsCommittedRecordMsg" }
case class WhiteboardElementsCommittedRecordMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardElementsCommittedRecordMsgBody) extends BbbCoreMsg
case class WhiteboardElementsCommittedRecordMsgBody(pageId: String, userId: String, elements: Vector[Map[String, Any]], pageRefs: Map[String, PageRef])

// bbb-whiteboard-server -> apps: the cursors that moved on a page since the last message (at most one
// message per page and tick), in page units. Sent only for a meeting whose snapshot said `recorded`.
object WhiteboardCursorsMovedEvtMsg { val NAME = "WhiteboardCursorsMovedEvtMsg" }
case class WhiteboardCursorsMovedEvtMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardCursorsMovedEvtMsgBody) extends WhiteboardServerStandardMsg
case class WhiteboardCursorsMovedEvtMsgBody(pageId: String, cursors: Vector[WhiteboardCursorVO])
case class WhiteboardCursorVO(userId: String, x: Double, y: Double)

// apps -> recorder: the same cursors with the presentation and position of their page
object WhiteboardCursorsMovedRecordMsg { val NAME = "WhiteboardCursorsMovedRecordMsg" }
case class WhiteboardCursorsMovedRecordMsg(header: BbbCoreHeaderWithMeetingId, body: WhiteboardCursorsMovedRecordMsgBody) extends BbbCoreMsg
case class WhiteboardCursorsMovedRecordMsgBody(pageId: String, cursors: Vector[WhiteboardCursorVO], pageRefs: Map[String, PageRef])

// apps -> bbb-whiteboard-server: a published poll result to draw on a page. x, y, width and height
// are in page units (the bottom right corner of the page).
object PollResultForWhiteboardEvtMsg { val NAME = "PollResultForWhiteboardEvtMsg" }
case class PollResultForWhiteboardEvtMsg(header: BbbCoreHeaderWithMeetingId, body: PollResultForWhiteboardEvtMsgBody) extends BbbCoreMsg
case class PollResultForWhiteboardEvtMsgBody(
    pageId:         String,
    pollId:         String,
    requesterId:    String,
    questionText:   String,
    questionType:   String,
    answers:        Vector[PollResultForWhiteboardAnswerVO],
    numRespondents: Int,
    numResponders:  Int,
    x:              Double,
    y:              Double,
    width:          Int,
    height:         Int
)
case class PollResultForWhiteboardAnswerVO(id: Int, key: String, numVotes: Int, isCorrectAnswer: Boolean)
