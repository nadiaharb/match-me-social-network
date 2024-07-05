import React, { useState, useEffect } from "react";
import axios from 'axios';
import { REACT_SERVER, GO_SERVER } from '../config';


const Recs = () => {
    const [currentUserId, setCurrentUserId] = useState(null);
    const [userRecs, setUserRecs] = useState([]);

    useEffect(() => {
        const fetchUserData = async () => {
            try {
                // Simulating current user ID from headers
                const currentUserIdFromHeader = "1";
                setCurrentUserId(currentUserIdFromHeader);

                const response = await axios.get(`${GO_SERVER}/api/users/${currentUserIdFromHeader}/fullrecs`);
                setUserRecs(response.data);

                // Log userRecs here to see the updated state after setting

            } catch (error) {
                console.error('Error fetching user recommendations data:', error);
            }
        };

        fetchUserData();
    }, [currentUserId]); // Include currentUserId in dependency array
    const handleDeleteRecommendation = async (recommendedUserId) => {
        try {
           await axios.put(`${GO_SERVER}/api/users/${currentUserId}/recommendations`, {
                senderId: currentUserId,
                recommendedUserId: recommendedUserId,
                action:"delete"
            });
           const updatedRecs = await axios.get(`${GO_SERVER}/api/users/${currentUserId}/fullrecs`);
           setUserRecs(updatedRecs.data);
        } catch (error) {
            console.error('Error deleting recommendation:', error);
        }
    };
    /*
    const handleSendRequest = async (recommendedUserId) => {
        try {
           // const response = await axios.post(`${GO_SERVER}/api/users/${currentUserId}/send-request`);
            // Handle successful request
            //recommendedUserId, action
            console.log("send req from to",currentUserId,recommendedUserId)
        } catch (error) {
            console.error('Error sending request:', error);
            //<button onClick={() => handleSendRequest(item.recommended_user.ID)}>Send Request</button>
        }
    };
    */
    return (
        <div>
            <h1>Recommended</h1>
            {userRecs ? (
                <ul>
                    {userRecs.map((item, index) => (
                        <li key={item.recommended_user.ID}>
                            <div><a href={`${REACT_SERVER}/users/${item.recommended_user.ID}`} rel="noopener noreferrer">
                                ID: {item.recommended_user.ID}
                            </a></div>
                            <div>Name: {item.recommended_user.Name}</div>
                            <div>Profile Picture: <img src={`${GO_SERVER}${item.recommended_user.ProfilePicture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
                            <div>About Me: {item.recommended_user.AboutMe}</div>
                            <button onClick={() => handleDeleteRecommendation(item.recommended_user.ID)}>Delete</button>
                        
                        </li>
                    ))}
                </ul>
            ) : (
                <p>U dont have any recommendations</p>
            )}

        </div>
    );
};


export default Recs