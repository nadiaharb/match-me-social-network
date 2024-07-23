import React, { useState, useEffect, useContext } from "react";
import axios from "../axiosConfig";
import { useParams, Link, useNavigate } from "react-router-dom";
import UpdateProfileModal from '../utils/profileUtils';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';
import { getUserLocation } from '../utils/getLocation'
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
        validationStatus: null
    });
    const [incomingReqs, setIncomingReqs] = useState(null);
    const { userId: paramUserId } = useParams();
    const navigate = useNavigate();

    const userId = parseInt(paramUserId) || authState.userID;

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

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                // Validate access to the profile
                const validationResponse = await axios.get(`${GO_SERVER}/validate/${userId}`);
                if (validationResponse.data !== 'Authorized') {
                    setUiState(prevState => ({ ...prevState, validationStatus: 'unauthorized' }));
                    return;
                }

                setUiState(prevState => ({ ...prevState, validationStatus: 'authorized' }));

                // Fetch user data if validation passed
                const baseURL = userId === authState.userID ? `${GO_SERVER}/me` : `${GO_SERVER}/api/users/${userId}`;

                const fetchData = async (url, setStateKey) => {
                    try {
                        const response = await axios.get(url);
                        setUserProfile(prevState => ({
                            ...prevState,
                            [setStateKey]: response.data
                        }));
                    } catch (error) {
                        console.error(`Error fetching data from ${url}:`, error);
                    }
                };

                await fetchData(`${baseURL}`, 'user');
                await fetchData(`${baseURL}/profile`, 'about');
                await fetchData(`${baseURL}/bio`, 'bio');
                await fetchData(`${baseURL}/location`, 'location');
                await fetchData(`${GO_SERVER}/api/users/${userId}/incominglist`, 'incomingReqs');
                await fetchData(`${GO_SERVER}/api/users/${userId}/connections`, 'connections');
            } catch (error) {
                if (error.response && error.response.status === 401) {
                    setUiState(prevState => ({ ...prevState, validationStatus: 'unauthorized' }));
                } else {
                    console.error('Error validating or fetching user data:', error);
                }
            }
        };
        if (authState.userID) {
            fetchUserData();

        }
    }, [authState.userID, paramUserId, userId]);

    const handleUpdateBio = () => {
        navigate(`/update_bio`);
    };
    const handleSetLocation = () => {
        console.log('set location')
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

                console.log('Location set successfully:', { location, radius });

                const response = await axios.get(`${GO_SERVER}/api/users/${userId}/location`);
                const newLocation = response.data.location;

                // Update only the location part of the userProfile state
                setUserProfile(prevProfile => ({
                    ...prevProfile,
                    location: { location, radius }
                }));

                console.log('New data fetched successfully.');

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
            // console.log(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`);
            //console.log(`Receiver: ${userId}`);

            await axios.put(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`, {
                sender: parseInt(authState.userID, 10),
                receiver: parseInt(userId, 10),
            });

            const updatedIncomingRequestsResponse = await axios.get(
                `${GO_SERVER}/api/users/${userId}/incominglist`
            );

            setIncomingReqs(updatedIncomingRequestsResponse.data);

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
            return <span style={{ color: 'green' }}>You are friends with {user.name}</span>;
        }
        if (userProfile.incomingReqs?.senders_ids?.includes(parseInt(authState.userID))) {
            return <span style={{ color: 'red' }}>Your request to {user.name} is pending</span>;
        }
        return <button onClick={() => handleSendRequest(user.ID)}>Send request</button>;
    };
    const { user, about, bio } = userProfile;
    const { isModalOpen, showSuccessMessage, validationStatus } = uiState;
    if (validationStatus === 'unauthorized') {
        return <p>Unauthorized access</p>;
    }

    return (
        <div>
            {userProfile.user ? (
                <div>
                    {showSuccessMessage && (
                        <div
                            style={{
                                color: 'red',
                                fontWeight: 'bold',
                                padding: '10px',
                                marginBottom: '10px',
                                border: '1px solid red',
                                borderRadius: '5px',
                            }}
                        >
                            Request sent successfully!
                        </div>
                    )}
                    <h1>User Profile</h1>
                    <div>Users' ID: {userProfile.user.id}</div>
                    <div>Name: {userProfile.user.name}</div>
                    <div>
                        Profile Picture:
                        {userProfile.user.profile_picture && (
                            <img
                                src={`${GO_SERVER}${userProfile.user.profile_picture}`}
                                alt="Profile"
                                style={{ maxWidth: '100px', maxHeight: '100px' }}
                            />
                        )}
                    </div>
                    {userProfile.about ? (
                        <div>
                            <h2>About</h2>
                            <div>{userProfile.about.about_me}</div>
                            {authState.userID === userId ? (
                                <>
                                    <button onClick={handleUpdateProfile}>Update Your Profile</button>
                                    <UpdateProfileModal
                                        userId={userId}
                                        isOpen={isModalOpen}
                                        onClose={handleCloseModal}
                                        existingName={userProfile.user.name}
                                        existingAboutMe={userProfile.about.about_me}
                                        existingProfilePic={userProfile.user.profile_picture}
                                        onProfileUpdate={handleProfileUpdate}
                                    />
                                    <li>
                                        <Link to={`/connections`}>Connections</Link>
                                    </li>
                                </>
                            ) : (
                                <>
                                    <li>
                                        <Link to={`/connections/${userId}`}>Connections</Link>
                                    </li>
                                    {getRequestStatusMessage(userProfile.user)}
                                </>
                            )}
                        </div>
                    ) : (
                        <p>Loading about...</p>
                    )}
                    {userProfile.bio ? (
                        <div>
                            <h2>Bio</h2>
                            {Object.entries(userProfile.bio).map(([key, value]) => (
                                <div key={key}>
                                    <strong>{key.replace(/_/g, ' ')}:</strong> {value ?? 'N/A'}
                                </div>
                            ))}
                            {authState.userID === userId && (
                                <button onClick={handleUpdateBio}>Update Your Bio</button>
                            )}
                        </div>
                    ) : (
                        <p>The bio information hasn't been added yet.</p>
                    )}
                    {userProfile.location ? (
                        <div>
                            <h2>Location</h2>
                            {userProfile.location.location ? (
                                <>
                                    <div>{userProfile.location.location}</div>
                                    <div>Radius: {userProfile.location.radius}</div>
                                </>
                            ) : (
                                <p>Location not set</p>
                            )}
                            {authState.userID === userId && (
                                <>
                                    <button onClick={handleSetLocation}>Set Location</button>
                                    <p>OR</p>
                                    <button onClick={handleLocateMe}>Locate Me</button>
                                </>
                            )}
                        </div>
                    ) : (
                        <p>Loading location...</p>
                    )}
                </div>
            ) : (
                <p>Loading user profile...</p>
            )}
        </div>
    );

};

export default User;