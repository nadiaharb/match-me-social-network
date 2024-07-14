Placeholder

I think we should change our DB schema entirely, it is not a good idea to store bios and about_me directly inside the users table as they require more data than a single field.

TO BE FIXED:
1.BIO remove unnecessary fields 

TO-DO:
1. Lets make sure we display a minimal dashboard with user data as per spec via accessing user.id from JWT
2. Real-Time Chat making sure backend is used that data exchange is secure

Thoughts:
apis.go should probably be renamed and moved to services layer to better align with MVCS principles since this is more or less the layer that handles API base logic.
Consider migrating /home contents as a dashboard partially? Idk? bad/good idea?