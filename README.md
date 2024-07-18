I think we should change our DB schema entirely, it is not a good idea to store bios and about_me directly inside the users table as they require more data than a single field.

TO BE FIXED:
1.BIO remove unnecessary fields 

TO-DO:
1. Lets make sure we display a minimal dashboard with user data as per spec via accessing user.id from JWT
2. Real-Time Chat making sure backend is used that data exchange is secure

Thoughts:
apis.go should probably be renamed and moved to services layer to better align with MVCS principles since this is more or less the layer that handles API base logic.
Consider migrating /home contents as a dashboard partially? Idk? bad/good idea?

Consider error handling for db calls.

If the id is not found, or the user does not have permission to view that profile, it must return HTTP404. DONE

The user can specify preference which target biographical data points. DONE

The email address is not shown, except to the owner of the profile.

The email address is not returned in API calls for other users

Chats are ordered with the most recently active chat first.
Both users see the same chat history.
The chat history API data is paginated.
The realtime implementation does not rely on polling.
Chat is only possible between connected profiles.
The chat works in real time.
Chat messages feature a date and time.
An unread message icon appears when new chat messages are received in real time.
A chat history can be reached from the connected user's profile.
// BONUS
A typing in progress indicator is shown.
An offline/online indicator is shown on profile and chat views.


The application is secure. Information is appropriately shown to the correct authenticated users only. DONE
A method was provided to load fictitious users into the system (minimum 100). // Just change the existing one
// Check backend compatibility
Users can only see profile information when properly allowed.  DONE

    They are recommended
    There is an outstanding connection request
    They are connected


The users endpoints return HTTP404 when the id is not found. DONE

This includes when the user is not allowed to see a profile. This is not quite how HTTP404 is described, but it means that a bad actor cannot distinguish between "does not exist", and "has blocked the user".


The application is responsive for mobile and desktop browsers.

Recommendations handling should be made less intensive.  DONE