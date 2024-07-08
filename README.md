Placeholder

I think we should change our DB schema entirely, it is not a good idea to store bios and about_me directly inside the users table as they require more data than a single field.

TO BE FIXED:
1. On profileUpdate data on the page get updated only after reload
2. GO_SERVER and REACT_SERVER vars should be retrieved from .env!!!!!!!At the moment they declared in the files.
3.warning.js:34 Warning: react-modal: App element is not defined. Please use `Modal.setAppElement(el)` or set `appElement={el}`. This is needed so screen readers don't see main content when modal is opened. It is not recommended, but you can opt-out by setting `ariaHideApp={false}`.
4. ALLUSERS route doesnt work

TO-DO:
1. Lets make sure we display a minimal dashboard with user data as per spec via accessing user.id from JWT
2. Real-Time Chat making sure backend is used that data exchange is secure

Thoughts:
apis.go should probably be renamed and moved to services layer to better align with MVCS principles since this is more or less the layer that handles API base logic.
Consider migrating /home contents as a dashboard partially? Idk? bad/good idea?