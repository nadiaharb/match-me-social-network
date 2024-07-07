import React, { useState, useEffect, useMemo, useContext } from "react";
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams, Link } from "react-router-dom";
import UpdateProfileModal from '../utils/profileUtils';
import { useNavigate } from 'react-router-dom';
import { GO_SERVER } from '../config';

const User = () => {
    const [user, setUser] = useState(null);
    const [about, setAbout] = useState(null);
    const [bio, setBio] = useState(null);
    const [currentUserId, setCurrentUserId] = "1"//should be logged user
    const [isModalOpen, setIsModalOpen] = useState(false);
    const { userId: paramUserId } = useParams();
    const navigate = useNavigate();
    const [showSuccessMessage, setShowSuccessMessage] = useState(false);
    const [incomingReqs, setIncomingReqs]=useState(null)
    // If userId is not present in URL, set it to a default value
    const userId = paramUserId || currentUserId;
    const handleCloseModal = () => {
        setIsModalOpen(false);
    };
    const handleProfileUpdate = async (updatedUser) => {
        setUser(updatedUser);
        setAbout({ about_me: updatedUser.aboutMe });
    };
    
    useEffect(() => {
        const fetchUserData = async () => {
            try {
                const isCurrentUser = !userId || userId === currentUserId.toString();
                const baseURL = isCurrentUser ? `${GO_SERVER}/me` : `${GO_SERVER}/api/users/${userId}`;
                const fetchData = async (url, setState) => {
                    try {
                        const response = await axios.get(url);
                        setState(response.data);
                    } catch (error) {
                        console.error(`Error fetching data from ${url}:`, error);
                    }
                };

                const userRequest = fetchData(`${baseURL}`, setUser);
                const aboutRequest = fetchData(`${baseURL}/profile`, setAbout);
                const bioRequest = fetchData(`${baseURL}/bio`, setBio);
                //Cant use currentUserId????????
                const incomingRequestsRequest = fetchData(`${GO_SERVER}/api/users/${userId}/incominglist`, setIncomingReqs);
                await Promise.all([userRequest, aboutRequest, bioRequest, incomingRequestsRequest]);
                
            } catch (error) {
                console.error('Error fetching user data:', error);
            }
        };

        fetchUserData();
    }, [userId]);

    const handleUpdateBio = () => {

        navigate(`/updatebio`);

    };


    const handleUpdateProfile = () => {

        setIsModalOpen(true);
    };
    const handleSendRequest= async ()=>{
       
        try{
        const response= await axios.put(`${GO_SERVER}/api/users/${userId}/incomingreq`,{
           sender: currentUserId,
           receiver: userId

        })
         // Update incoming requests after sending the request
         const updatedIncomingRequestsResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`);
         setIncomingReqs(updatedIncomingRequestsResponse.data);
        setShowSuccessMessage(true); // Display success message
        setTimeout(() => {
            setShowSuccessMessage(false); // Remove success message after 5 seconds
        }, 5000);
        
        }catch (error){
            console.error('Error sending request:', error);
        }
    }
    const getRequestStatusMessage = useMemo(() => {
        //console.log(incomingReqs); // This should log once on initial render

        return (user) => {
            
            if(incomingReqs!==null && incomingReqs.senders_ids!=null){
                console.log(incomingReqs)
                if ( incomingReqs.senders_ids.includes(parseInt(currentUserId))) {
                    return <span style={{ color: 'red' }}>Your request to {user.name} is pending</span>;
                }
            }
            
            return (
                <button onClick={handleSendRequest}>Send request</button>
            );
        };
    }, [incomingReqs, currentUserId]);

    return (
        <div>
            {user ? (
                <div>
                     {showSuccessMessage && (
                <div style={{ color: 'red', fontWeight: 'bold', padding: '10px', marginBottom: '10px', border: '1px solid red', borderRadius: '5px' }}>
                    Request sent successfully!
                </div>
            )}
                    <h1>User Profile</h1>
                    <div>Current: {currentUserId}</div>
                    <div>userID: {userId}</div>
                    <div>ID: {user.id}</div>
                    <div>Name: {user.name}</div>
                    <div>Profile Picture: <img src={`${GO_SERVER}${user.profile_picture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
                    {about ? (
                        <div>
                            <h2>About</h2>
                            <div>{about.about_me}</div>
                            {currentUserId === userId ? (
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
                                <li><Link to={`/connections`}>Connections</Link></li>
                            </>
                        ) : (
                            <>
                            <li><Link to={`/connections/${userId}`}>Connections</Link></li>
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
                                     <strong>{key.replace(/_/g, ' ')}:</strong> {value !== null ? value : 'N/A'}
                                </div>
                            ))}
                            {currentUserId === userId && (

                                <button onClick={handleUpdateBio}>Update Your Bio</button>
                                


                            )}
                        </div>
                    ) : (
                        <p>The  bio information hasn't been added yet.</p>
                    )}
                </div>
            ) : (
                <p>Loading user profile...</p>
            )}
        </div>
    );
}
export default User;