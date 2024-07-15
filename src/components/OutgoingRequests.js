import React, {useEffect,useState, useContext} from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';
import { AuthContext } from './AuthContext';


const OutgoingRequests =()=>{
    const { authState } = useContext(AuthContext);
    const [outgoingReqs, setOutgoingReqs]=useState(null)
    
   const userId = authState.userID;
    useEffect (()=>{
        if (!authState.isLoading){
            const userId = authState.userID;
        const fetchUserData=(async()=>{
           try{

            const response= await axios.get(`${GO_SERVER}/api/users/${userId}/outgoinglist`)
            setOutgoingReqs(response.data)
            console.log(response.data)   
        }catch (error){
            console.error('Error fetching user recommendations data:', error);
           }
        })
        fetchUserData()
        }
        
    }, [userId])
    const handleDeleteRequest = async (userIdToDelete) => {
        try {
            const response = await axios.put(`${GO_SERVER}/api/users/${userId}/outgoinglist`, {
                userIdToDelete: userIdToDelete
            
            });
            console.log(`Delete request to user ID: ${userIdToDelete}`);
            const updatedResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/outgoinglist`);
            setOutgoingReqs(updatedResponse.data)
        } catch (error) {
            console.error('Error deleting request:', error);
        }
    };
    return (
        <div>
        <h1>Outgoing Requests</h1>
        {outgoingReqs && outgoingReqs.receivers_ids !== null ? (
            outgoingReqs.received_users.map((user) => (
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
                                onClick={() => handleDeleteRequest(user.ID)}
                                value={user.ID} 
                            >
                                Delete
                            </button>
                        </div>
                    )}
                </div>
            ))
        ) : (
            <p>No outgoing requests</p>
        )}
    </div>

    )
}


export default OutgoingRequests