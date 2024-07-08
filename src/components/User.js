import React, { useState, useEffect, useContext } from "react";
import axios from "../axiosConfig";
import { useParams, Link, useNavigate } from "react-router-dom";
import UpdateProfileModal from '../utils/profileUtils';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';

const User = () => {
    const { authState } = useContext(AuthContext);
    const [userProfile, setUserProfile] = useState({
        user: null,
        about: null,
        bio: null
    });
    const [uiState, setUiState] = useState({
        isModalOpen: false,
        showSuccessMessage: false
    });
    const [incomingReqs, setIncomingReqs] = useState(null);
    const { userId: paramUserId } = useParams();
    const navigate = useNavigate();

    const userId = paramUserId || authState.userID;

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

            try {
                await Promise.all([
                    fetchData(`${baseURL}`, 'user'),
                    fetchData(`${baseURL}/profile`, 'about'),
                    fetchData(`${baseURL}/bio`, 'bio'),
                    fetchData(`${GO_SERVER}/api/users/${authState.userID}/incominglist`, 'incomingReqs')
                ]);
            } catch (error) {
                console.error('Error fetching user data:', error);
            }
        };
        if (authState.userID) {
            fetchUserData();
        }
    }, [authState.userID, paramUserId, userId]);

    const handleUpdateBio = () => {
        navigate(`/updatebio`);
    };

    const handleUpdateProfile = () => {
        setUiState(prevState => ({ ...prevState, isModalOpen: true }));
    };

    const handleSendRequest = async () => {
        try {
            console.log(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`);
            console.log(`Receiver: ${userId}`);

            await axios.put(`${GO_SERVER}/api/users/${authState.userID}/incomingreq`, {
                sender: parseInt(authState.userID, 10),
                receiver: parseInt(userId, 10),
            });

            const updatedIncomingRequestsResponse = await axios.get(
                `${GO_SERVER}/api/users/${authState.userID}/incominglist`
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
        if (incomingReqs?.senders_ids?.includes(parseInt(authState.userID))) {
            return <span style={{ color: 'red' }}>Your request to {user.name} is pending</span>;
        }
        return <button onClick={handleSendRequest}>Send request</button>;
    };
    const { user, about, bio } = userProfile;
    const { isModalOpen, showSuccessMessage } = uiState;

    return (
        <div>
            {user ? (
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
                    <div>Users' ID: {user.id}</div>
                    <div>Name: {user.name}</div>
                    <div>
                        Profile Picture:
                        {user.profile_picture && (
                            <img
                                src={`${GO_SERVER}${user.profile_picture}`}
                                alt="Profile"
                                style={{ maxWidth: '100px', maxHeight: '100px' }}
                            />
                        )}
                    </div>
                    {about ? (
                        <div>
                            <h2>About</h2>
                            <div>{about.about_me}</div>
                            {authState.userID === userId ? (
                                <>
                                    <button onClick={handleUpdateProfile}>Update Your Profile</button>
                                    <UpdateProfileModal
                                        userId={userId}
                                        isOpen={isModalOpen}
                                        onClose={handleCloseModal}
                                        existingName={user.name}
                                        existingAboutMe={about.about_me}
                                        existingProfilePic={user.profile_picture}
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
                                    {getRequestStatusMessage(user)}
                                </>
                            )}
                        </div>
                    ) : (
                        <p>Loading about...</p>
                    )}
                    {bio ? (
                        <div>
                            <h2>Bio</h2>
                            {Object.entries(bio).map(([key, value]) => (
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
                </div>
            ) : (
                <p>Loading user profile...</p>
            )}
        </div>
    );
};

export default User;