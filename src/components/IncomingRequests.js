import React, {useEffect,useState} from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';
import AcceptRequest from '../utils/incomingListUtils';

const IncomingRequests =()=>{
    const [currentUserId, setCurrentUserId]=useState(null)
    const { userId }=useParams()
    const [incomingReqs, setIncomingReqs]=useState(null)

    useEffect (()=>{
        const fetchUserData=(async()=>{
           try{
            // Simulating current user ID from headers
        const currentUserIdFromHeader = "3";
        setCurrentUserId(currentUserIdFromHeader)
            const response= await axios.get(`${GO_SERVER}/api/users/${userId}/incominglist`)
            setIncomingReqs(response.data)
           // console.log(response.data)   
        }catch (error){
            console.error('Error fetching user recommendations data:', error);
           }
        })
        fetchUserData()
    }, [userId])
    const handleRequest = async (userIdToAccept, action) => {
        try {
            const response = await axios.put(`${GO_SERVER}/api/users/${userId}/incominglist`, {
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
        <div>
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
                    {currentUserId === userId && (
                        <div>
                            <button
                                onClick={() => handleRequest(user.ID, "accept")}
                                value={user.ID}
                                style={{ marginRight: '10px' }}
                            >
                                Accept
                            </button>
                            <button
                                onClick={() => handleRequest(user.ID,"decline")}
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