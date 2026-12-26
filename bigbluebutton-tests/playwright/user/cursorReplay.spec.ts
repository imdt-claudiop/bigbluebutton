import { elements as e } from '../core/elements';
import { Page } from '../core/page';
import { test } from '../core/setup/fixtures';
import { MultiUsers } from './multiusers';
import { drawArrow, openLockViewers } from './util';

/**
 * bbb-whiteboard-server gives a user who opens the board the cursors that are on it, so the board is
 * populated on arrival rather than staying without cursors until somebody moves.
 *
 * The "see other viewers' cursors" lock covers viewer cursors only; a moderator's is always visible.
 * `lockSeeOtherViewersCursor` only ever has a viewer cursor on the board, so it cannot tell a
 * correctly filtered answer from no answer at all.
 */
class CursorReplay extends MultiUsers {
  /**
   * Puts a moderator cursor and a viewer cursor on the board, turns the lock on, then joins a third
   * user. That user is locked on arrival and must see the moderator's cursor and only that one.
   */
  async lockedJoinerStillGetsTheModeratorCursor() {
    await this.modPage.waitForSelector(e.whiteboard);
    await this.modPage.waitAndClick(e.multiUsersWhiteboardOn);

    // The cursor the lock must withhold: the viewer's pointer stays on the board.
    await this.initUserPage();
    await this.userPage.waitForSelector(e.whiteboard);
    await drawArrow(this.userPage);

    await openLockViewers(this.modPage);
    await this.modPage.waitAndClick(e.participantPermissionsTab);
    await this.modPage.waitAndClickElement(e.hideViewersCursor);
    await this.modPage.waitAndClick(e.applyLockSettings);

    // The cursor the lock does not cover. After the settings: a pointer that leaves the board takes
    // its cursor with it.
    await this.modPage.page.locator(e.whiteboard).hover();
    await this.userPage.hasElementCount(
      e.whiteboardCursorIndicator,
      1,
      'precondition: the viewer on the board should see the moderator cursor',
    );
    await this.modPage.hasElementCount(
      e.whiteboardCursorIndicator,
      1,
      'precondition: the moderator should see the viewer cursor',
    );

    const { context } = this.modPage;
    if (!context) throw new Error('no browser context on modPage');
    const lockedJoiner = new Page(this.browser, await context.newPage(), this.modPage.testInfo);
    await lockedJoiner.init(false, { fullName: 'LockedJoiner', meetingId: this.modPage.meetingId });
    await lockedJoiner.waitForSelector(e.whiteboard);
    // Nobody moves: what the joiner shows is what it was given on arrival.
    await lockedJoiner.hasElementCount(
      e.whiteboardCursorIndicator,
      1,
      'a locked viewer who joins should see one cursor',
    );
    await lockedJoiner.hasText(
      e.whiteboardCursorIndicator,
      this.modPage.username,
      'the cursor a locked viewer sees on arrival should be the moderator one',
    );
  }
}

test.describe('Cursor replay on join', { tag: '@ci' }, () => {
  test('Locked viewer joining is given the moderator cursor only', async ({ browser, context, page }, testInfo) => {
    test.setTimeout(240_000);
    const cursorReplay = new CursorReplay(browser, context);
    await cursorReplay.initModPage(page, { testInfo });
    await cursorReplay.lockedJoinerStillGetsTheModeratorCursor();
  });
});
