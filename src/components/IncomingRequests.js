import React, { useEffect, useState, useContext } from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { GO_SERVER } from '../config';
import AcceptRequest from '../utils/incomingListUtils';
import { AuthContext } from './AuthContext';

const IncomingRequests = () => {
    const { authState } = useContext(AuthContext);
   // const { userId: paramUserId } = useParams();
  
    const [incomingReqs, setIncomingReqs] = useState(null)
    // If userId is not present in URL, set it to a default value
    console.log(`Incoming Requests loaded!`)
    //const userId = paramUserId || authState.userID;
    const userId =authState.userID;
    useEffect(() => {
        if (!authState.isLoading) {
            const userId = authState.userID;
            const fetchUserData = async () => {
                try {
                    const response = await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`);
                    setIncomingReqs(response.data);
                } catch (error) {
                    console.error('Error fetching user recommendations data:', error);
                }
            };
            fetchUserData();
        }
    }, [authState.isLoading, userId, authState.userID]);
    const handleRequest = async (userIdToAccept, action) => {
        try {
            await axios.put(`${GO_SERVER}/api/users/${userId}/incominglist`, {
                acceptedUserId: userIdToAccept,
                action: action
            });
            // alert('Data sent successfully');
            const updatedResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`);
            setIncomingReqs(updatedResponse.data);
        } catch (error) {
            console.error('Error sending request:', error);
        }
    };

    return (
        <div className-="reqs-container">
            <h1>Incoming Requests</h1>
            {incomingReqs && incomingReqs.senders_ids !== null ? (
                incomingReqs.sender_users.map((user) => (
                    <div key={user.ID}>
                        <h2>{user.Name}</h2>
                        <img
                            src={`${GO_SERVER}${user.ProfilePicture}`}
                            alt={user.Name}
                            style={{ width: '100px', height: '100px' }}
                        />
                        {authState.userID === userId && (
                            <div>
                                <button
                                    onClick={() => handleRequest(user.ID, "accept")}
                                    value={user.ID}
                                    style={{ marginRight: '10px' }}
                                >
                                    Accept
                                </button>
                                <button
                                    onClick={() => handleRequest(user.ID, "decline")}
                                    value={user.ID}
                                >
                                    Decline
                                </button>
                            </div>
                        )}
                    </div>
                ))
            ) : (
                <p>No incoming requests</p>
            )}
        </div>

    )
}


export default IncomingRequests