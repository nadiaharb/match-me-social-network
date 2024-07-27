import React, { useState, useEffect, useContext, useRef } from "react";
import axios from "../axiosConfig";
import { useParams, Link, useNavigate } from "react-router-dom";
import UpdateProfileModal from '../utils/profileUtils';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import { getUserLocation } from '../utils/getLocation'
import '../css/profile.css'
const User = () => {
    const { authState } = useContext(AuthContext);
    const [userProfile, setUserProfile] = useState({
        user: null,
        about: null,
        bio: null,
        location: null,
        connections: null
    });
    const [uiState, setUiState] = useState({
        isModalOpen: false,
        showSuccessMessage: false,
        validationStatus: null,
        loading: true
    });
    const { userId: paramUserId } = useParams();
    const navigate = useNavigate();
    const [isOnline, setIsOnline] = useState(false);
    const socketRef = useRef(null);

    const userId = parseInt(paramUserId) || authState.userID;
    const [activeSection, setActiveSection] = useState('about'); // Default to 'about

    const handleSectionClick = (section) => {
        setActiveSection(section);
    };

    const handleCloseModal = () => {
        setUiState(prevState => ({ ...prevState, isModalOpen: false }));
    };


    const handleProfileUpdate = (updatedUser) => {
        setUserProfile(prevState => ({
            ...prevState,
            user: updatedUser,
            about: { about_me: updatedUser.aboutMe }
        }));
    };
    const fetchData = async (url, setStateKey) => {
        try {
            const response = await axios.get(url);

            setUserProfile(prevState => ({
                ...prevState,
                [setStateKey]: response.data
            }));
        } catch (error) {
            if (error.response && error.response.status === 404) {
                setUiState(prevState => ({ ...prevState, validationStatus: 'unauthorized' }));

                throw new Error('Unauthorized');
            } else {
                console.error(`Error fetching data from ${url}:`, error);
            }
        }
    };

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                const baseURL = userId === authState.userID ? `${GO_SERVER}/me` : `${GO_SERVER}/api/users/${userId}`;


                await fetchData(`${baseURL}`, 'user');
                await fetchData(`${baseURL}/profile`, 'about');
                await fetchData(`${baseURL}/bio`, 'bio');
                await fetchData(`${baseURL}/location`, 'location');
                await fetchData(`${GO_SERVER}/api/users/${userId}/incominglist`, 'incomingReqs');
                await fetchData(`${GO_SERVER}/api/users/${userId}/connections`, 'connections');
                setUiState(prevState => ({ ...prevState, validationStatus: 'authorized', loading: false }));
            } catch (error) {
                if (error.message === 'Unauthorized') {
                    return;
                }
                console.error('Error validating or fetching user data:', error);
            }
        };

        if (authState.userID) {
            fetchUserData();
        }
    }, [authState.userID, paramUserId, userId]);

    useEffect(() => {

    
        const wsProtocol = GO_SERVER.startsWith('https') ? 'wss:' : 'ws:';
        const wsUrl = `${wsProtocol}//${GO_SERVER.replace(/^https?:\/\//, '')}/ws/users?token=${document.cookie}`;
        console.log(`Connecting to WebSocket URL: ${wsUrl}`);
        socketRef.current = new WebSocket(wsUrl);

        // Handle WebSocket connection open event
        socketRef.current.onopen = () => {
            console.log('WebSocket connection established');
            
            // Start heartbeat (ping) mechanism
            const pingInterval = setInterval(() => {
                if (socketRef.current && socketRef.current.readyState === WebSocket.OPEN) {
                    socketRef.current.send(JSON.stringify({ type: 'ping' }));
                }
            }, 30000); // Ping every 30 seconds
    
            // Cleanup function to clear the ping interval when component unmounts
            return () => clearInterval(pingInterval);
        };
    
        // Handle WebSocket messages
        socketRef.current.onmessage = (event) => {
            try {
                const message = JSON.parse(event.data);
                console.log('Received message:', message, message.type);
    
                // Handle 'pong' message to confirm user is online
                if (message.type === 'pong') {
                    console.log("User online")
                    setIsOnline(true); // Mark user as online
                }
            } catch (error) {
                console.error('Error parsing message:', error);
            }
        };
    
        // Handle WebSocket connection closure
        socketRef.current.onclose = () => {
            console.log('WebSocket connection closed');
            setIsOnline(false); // Mark user as offline
        };
    
        // Handle WebSocket errors
        socketRef.current.onerror = (error) => {
            console.error('WebSocket error:', error);
            setIsOnline(false); // Mark user as offline on error
        };
    
        // Cleanup function to close the WebSocket connection when component unmounts
        return () => {
            if (socketRef.current) {
                socketRef.current.close();
            }
        };
    }, [userId]);

    const handleUpdateBio = () => {
        navigate(`/update_bio`);
    };
    const handleSetLocation = () => {

        navigate(`/set_location`)
    }
    const handleLocateMe = async () => {
        try {
            // Fetch the city name based on user's geolocation
            const cityName = await getUserLocation();

            if (cityName) {
                console.log("Received City Name:", cityName);
                const userId = authState.userID;
                const location = cityName;
                const radius = 30;



                await axios.put(`${GO_SERVER}/api/users/${userId}/location`, {
                    user_id: userId,
                    location: location,
                    radius: parseInt(radius, 10),
                });



                const response = await axios.get(`${GO_SERVER}/api/users/${userId}/location`);
                const newLocation = response.data.location;

                // Update only the location part of the userProfile state
                setUserProfile(prevProfile => ({
                    ...prevProfile,
                    location: { location, radius }
                }));



            } else {
                console.log("No city name available.");
            }
        } catch (error) {
            console.error("Error getting location:", error);
        }
    };
    const handleUpdateProfile = () => {
        setUiState(prevState => ({ ...prevState, isModalOpen: true }));
    };

    const handleSendRequest = async () => {
        try {

            console.log("sender", authState.userID, "receiver",userId)
            await axios.put(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`, {
                sender: parseInt(authState.userID, 10),
                receiver: parseInt(userId, 10),
            });
            await fetchData(`${GO_SERVER}/api/users/${userId}/incominglist`, 'incomingReqs');
            await fetchData(`${GO_SERVER}/api/users/${userId}/connections`, 'connections');
            setUiState(prevState => ({ ...prevState, showSuccessMessage: true }));
            setTimeout(() => {
                setUiState(prevState => ({ ...prevState, showSuccessMessage: false }));
            }, 5000);
        } catch (error) {
            console.error('Error sending request:', error);
            if (error.response) {
                // The request was made and the server responded with a status code
                // that falls out of the range of 2xx
                console.error('Error data:', error.response.data);
                console.error('Error status:', error.response.status);
                console.error('Error headers:', error.response.headers);
            } else if (error.request) {
                // The request was made but no response was received
                console.error('Error request:', error.request);
            } else {
                // Something happened in setting up the request that triggered an Error
                console.error('Error message:', error.message);
            }
        }
    };

    const getRequestStatusMessage = (user) => {
        if (userProfile.connections?.connected_users_ids?.includes(parseInt(authState.userID))) {
            return <span className="msg-span" style={{ color: 'green' }}>You are friends with {user.name}</span>;
        }
        if (userProfile.incomingReqs?.senders_ids?.includes(parseInt(authState.userID))) {
            return <span className="msg-span" style={{ color: 'red' }}>Your request to {user.name} is pending</span>;
        }
        return <button className="update-profile-btn" onClick={() => handleSendRequest(user.ID)} style={{ marginTop: '1.5rem' }}>Send request</button>;
    };
    const { user, about, bio } = userProfile;
    const { isModalOpen, showSuccessMessage, validationStatus } = uiState;
    if (validationStatus === 'unauthorized') {
        return <div className="container"><p style={{ marginLeft: '15rem', fontSize: '2rem' }}>User not found</p></div>
    }
    if (uiState.loading) {
        return <div className="container"><p style={{ marginLeft: '15rem', fontSize: '2rem' }}>Loading...</p></div>
    }
    return (

        <div className="container">
            {userProfile.user ? (
                <div id="content" className="p-0">
                    <div className="profile-header">
                        <div className="profile-header-cover"></div>

                        <div className="profile-header-content">
                            <div className="profile-header-img">
                                <img src={`${GO_SERVER}${userProfile.user.profile_picture}`} alt="" />
                               
                            </div>

                            <div className="profile-header-info">
                                <h3 className="m-t-sm">{userProfile.user.name}</h3>
                                {userProfile.location.location ? (

                                    <p className="m-b-sm"><i className="fa fa-globe" aria-hidden="true"></i>  {userProfile.location.location}
                                        <br></br><i className="fa fa-street-view" aria-hidden="true"></i>  {userProfile.location.radius}km</p>

                                ) : (
                                    <p className="m-b-sm"><i className="fa fa-globe" aria-hidden="true"></i> Location not set</p>
                                )}
                                {authState.userID === userId && (
                                    <button onClick={handleUpdateProfile} className=" update-profile-btn btn-xs btn-info mb-4">
                                        Edit Profile
                                    </button>
                                )}
                                <UpdateProfileModal
                                    userId={userId}
                                    isOpen={isModalOpen}
                                    onClose={handleCloseModal}
                                    existingName={userProfile.user.name}
                                    existingAboutMe={userProfile.about.about_me}
                                    existingProfilePic={userProfile.user.profile_picture}
                                    onProfileUpdate={handleProfileUpdate}
                                />
                            </div>
                        </div>

                        <ul className="profile-header-tab nav nav-tabs">
                            <li className="nav-item">
                                <a
                                    href="#"
                                    className={`nav-link_ ${activeSection === 'about' ? 'active' : ''}`}
                                    onClick={() => handleSectionClick('about')}
                                >
                                    ABOUT
                                </a>
                            </li>
                            {authState.userID === userId && (
                                <li className="nav-item">
                                    <a
                                        href="#"
                                        className={`nav-link_ ${activeSection === 'Manage Profile' ? 'active' : ''}`}
                                        onClick={() => handleSectionClick('Manage Profile')}
                                    >
                                        MANAGE PROFILE
                                    </a>
                                </li>
                            )}

                        </ul>
                    </div>
                    <div className="profile-container">
                    {isOnline && (
    <div className="status-container">                    
    <div className="online-indicator">
        <span className="blink"></span>
        <h4 className="online-text">Online</h4>
    </div>
    </div>
)}

                        {activeSection === 'about' && (
                            <div className="row row-space-20">
                                <div className="col-md-4">
                                    {authState.userID !== userId && getRequestStatusMessage(userProfile.user)}
                                    <ul className="profile-info-list">

                                        {userProfile.about ? (

                                            <>

                                                <li>
                                                    <div className="value">{userProfile.about.about_me}</div>
                                                </li>
                                            </>
                                        ) : (
                                            <li></li>
                                        )}

                                        {userProfile.bio ? (
                                            <>
                                                <li className="title-li" style={{ textAlign: 'left' }}>PERSONAL INFORMATION</li>
                                                {Object.entries(userProfile.bio).map(([key, value]) => {

                                                    if (key === 'user_id') return null; // Skip this key

                                                    return (
                                                        <li key={key}>
                                                            <div className="field">
                                                                {key.replace(/_/g, ' ').replace(/\b\w/g, char => char.toUpperCase())}

                                                                <div className="value">
                                                                    {value ?? 'N/A'}
                                                                </div>
                                                            </div>
                                                        </li>
                                                    );
                                                })}

                                            </>
                                        ) : (
                                            <p>The bio information hasn't been added yet.</p>
                                        )}


                                        {authState.userID === userId ? (
                                            <>
                                                <li className="title-li">
                                                    <Link to={`/connections`}>CONNECTIONS</Link>
                                                </li>
                                            </>
                                        ) : (
                                            <>
                                                <li className="title-li">
                                                    <Link to={`/connections/${userId}`}>CONNECTIONS</Link>
                                                </li>

                                            </>
                                        )}
                                        <li className="img-list">
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar2.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar3.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar4.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar5.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar6.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar7.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar8.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar1.png" alt="" /></a>
                                            <a href="#" className="m-b-5"><img src="https://bootdey.com/img/Content/avatar/avatar2.png" alt="" /></a>
                                        </li>
                                    </ul>


                                    <div>





                                    </div>
                                </div>
                            </div>
                        )}
                        {activeSection === 'Manage Profile' && (
                            <div>
                                {/* Render ABOUT content here */}
                                <p className="title-li">UPDATE YOUR BIO</p>
                                {authState.userID === userId && (
                                    <button onClick={handleUpdateBio} className="update-profile-btn" style={{ marginTop: "0" }}>Update Bio</button>
                                )}
                                {userProfile.location ? (
                                    <div>


                                        {authState.userID === userId && (
                                            <>
                                                <p className="title-li">SET LOCATION MANUALLY</p>
                                                <button className="update-profile-btn" onClick={handleSetLocation} style={{ marginTop: "0" }}>Set Location</button>
                                                <p className="title-li">LET US LOCATE YOU</p>
                                                <button className="update-profile-btn" onClick={handleLocateMe} style={{ marginTop: "0" }}>Locate Me</button>
                                            </>
                                        )}
                                    </div>
                                ) : (
                                    <p>Loading location...</p>
                                )}
                            </div>
                        )}
                    </div>
                </div>
            ) : (
                <p>Loading user profile...</p>
            )}
        </div>

    )

};

export default User;
