import { useMemo } from 'react';
import useDeduplicatedSubscription from '/imports/ui/core/hooks/useDeduplicatedSubscription';
import useMeeting from '/imports/ui/core/hooks/useMeeting';
import { filterByMeetingId } from '/imports/ui/core/utils/subscriptionFilters';
import {
  CURSOR_USERS_SUBSCRIPTION,
  CursorUser,
  CursorUsersResponse,
} from './queries';

/** Users allowed to show a cursor; where each one is comes from bbb-whiteboard-server. */
export const useCursorUsers = (): CursorUser[] => {
  const { data: meeting } = useMeeting((m) => ({ meetingId: m.meetingId }));

  const { data: usersData } = useDeduplicatedSubscription<CursorUsersResponse>(CURSOR_USERS_SUBSCRIPTION);
  const users = meeting?.meetingId
    ? filterByMeetingId(
      usersData?.user_whiteboardCursorAccess,
      meeting.meetingId,
      CURSOR_USERS_SUBSCRIPTION,
      (u: CursorUser) => ({ mismatchedUserId: u.userId, mismatchedName: u.name }),
    ) as CursorUser[]
    : [];
  const usersKey = JSON.stringify(users);

  return useMemo(() => users, [usersKey]);
};

export default useCursorUsers;
