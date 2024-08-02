import React, {useEffect,useState, useContext} from 'react';
import '../css/recs.css'
import axios from "../axiosConfig"
import { REACT_SERVER, GO_SERVER } from '../config';
import { AuthContext } from './AuthContext';
import { OnlineUsersContext } from '../utils/getStatus';

const OutgoingRequests =()=>{
    const { authState } = useContext(AuthContext);
    const [outgoingReqs, setOutgoingReqs]=useState(null)
    
   const userId = authState.userID;
   const onlineUsers = useContext(OnlineUsersContext);
   useEffect(() => {
    //console.log('Updated online users:', onlineUsers);
  }, [onlineUsers]);
    useEffect (()=>{
        if (!authState.isLoading){
            const userId = authState.userID;
        const fetchUserData=(async()=>{
           try{

            const response= await axios.get(`${GO_SERVER}/api/users/${userId}/outgoinglist`)
            setOutgoingReqs(response.data)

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
           
            const updatedResponse = await axios.get(`${GO_SERVER}/api/users/${userId}/outgoinglist`);
            setOutgoingReqs(updatedResponse.data)
        } catch (error) {
            console.error('Error deleting request:', error);
        }
    };
    return (
        <div className="recs-container">
        {outgoingReqs && outgoingReqs.receivers_ids !== null ? (
            <ul className="recs-ul">
                {outgoingReqs.received_users.map((user) => (
                    <li key={user.ID}>
                        <div className="wrapper">
                            <div className="top-icons"></div>
                            <div className="profile">
                                <img
                                    src={`${ GO_SERVER }${user.ProfilePicture}`}
                                    alt={user.Name}
                                    className="thumbnail"
                                />
                                <div className="check" style={{bottom:'10em'}}>
                                    <i className="fas fa-check"></i>
                                </div>
                                <a 
                                    href={`${REACT_SERVER}/users/${user.ID}`} 
                                    rel="noopener noreferrer"
                                >
                                    <h3 className="name">{user.Name}</h3>
                                </a>
                                {authState.userID === userId && (
                                    <div>
                                        <button
                                            type="button" 
                                            className="btn"
                                            onClick={() => handleDeleteRequest(user.ID)}
                                            value={user.ID}
                                        >
                                            Delete
                                        </button>
                                    </div>
                                )}
                            </div>
                        </div>
                    </li>
                ))}
            </ul>
        ) : (
            <div className="no-recs-container" style={{ height: '80vh' }}>
                <div id="no-rec-msg" style={{ display: 'block' }}>
                    <p>You haven’t sent any friend requests yet. Start connecting with others by exploring profiles and sending requests to grow your network!</p>
                    <img 
                        src="http://localhost:8080/public/static/media/logo.png" 
                        alt="Logo" 
                        style={{ height: '30rem', paddingTop: '5rem' }} 
                    />
                </div>
            </div>
        )}
    </div>
    

    )
}


export default OutgoingRequests