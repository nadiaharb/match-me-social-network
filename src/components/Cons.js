import React, { useState, useEffect, useContext } from 'react';
import { useNavigate } from 'react-router-dom';
//import axios from 'axios';
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';
import axios from "../axiosConfig"
import { AuthContext } from './AuthContext';


const Cons = () => {
  const { authState } = useContext(AuthContext);
  const [userConnections, setUserConnections] = useState([]);
  const { userId: paramUserId } = useParams();
  const userId = paramUserId || authState.userID;
  const navigate = useNavigate();

  useEffect(() => {
    console.log(`AuthState: ${authState.isLoading} ${authState.userID}`)
    if (!authState.isLoading && authState.userID !== null) { // Ensure userId is not null or undefined
      const fetchUserData = async () => {
        try {
          // Fetch user connections
          const responseRecs = await axios.get(`${GO_SERVER}/api/users/${userId}/connections`);
          const { connected_users_ids } = responseRecs.data;

          // Function to fetch user details
          const fetchUserDetails = async (userId) => {
            try {
              const [userResponse, profileResponse] = await Promise.all([
                axios.get(`${GO_SERVER}/api/users/${userId}`),
                axios.get(`${GO_SERVER}/api/users/${userId}/profile`),
                // axios.get(`${GO_SERVER}/api/users/${userId}/bio`) // do we need bio on this page?
              ]);

              return {
                user: userResponse.data,
                profile: profileResponse.data,
                // bio: bioResponse.data // Uncomment if needed
              };
            } catch (error) {
              console.error(`Error fetching data for user ID ${userId}:`, error);
              return null;
            }
          };

          const connectedUsersData = await Promise.all(
            connected_users_ids.map(fetchUserDetails)
          );

          const validConnectedUsersData = connectedUsersData.filter(userData => userData !== null);

          setUserConnections(validConnectedUsersData);
        } catch (error) {
          console.error('Error fetching user connections data:', error);
        }
      };

      fetchUserData();
    }
  }, [userId, authState.isLoading]); // Only run effect if userId changes

  const handleDeleteConnection = async (connectedUserId) => {
    try {
      await axios.put(`${GO_SERVER}/api/users/${userId}/connections`, {
        action: "delete",
        senderId: authState.userID,
        receiverId: connectedUserId
      });

      const updatedConnections = await axios.get(`${GO_SERVER}/api/users/${userId}/connections`);
      setUserConnections(updatedConnections.data);
    } catch (error) {
      console.error('Error deleting connection:', error);
    }
  };

  const startChat = async (connectedUserId) => {
    try {
      const response = await axios.post(`${GO_SERVER}/api/chat/sessions`, {
        user1Id: authState.userID,
        user2Id: connectedUserId
      });

      if (response.data && response.data.sessionId) {
        navigate(`/chat/${response.data.sessionId}`);
      } else {
        console.error('Failed to create chat session');
      }
    } catch (error) {
      console.error('Error starting chat:', error);
    }
  };

  return (
    <div>
      <h1>Connections</h1>
      {userConnections.length > 0 ? (
        <ul>
          {userConnections.map((item, index) => (
            <li key={item.user.id}>
              <div><a href={`${REACT_SERVER}/users/${item.user.id}`} rel="noopener noreferrer">
                ID: {item.user.id}
              </a></div>
              <div>Name: {item.user.name}</div>
              <div>Profile Picture: <img src={`${GO_SERVER}${item.user.profile_picture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
              <div>About Me: {item.profile.about_me}</div>
              {authState.userID === userId ? (
                <button onClick={() => handleDeleteConnection(item.user.id)}>Remove Connection</button>
              ) : (
                <p></p>
              )}
              {authState.userID === userId ? (
                <button onClick={() => startChat(item.user.id)}>Start Chatting</button>
              ) : (
                <p></p>
              )}
            </li>
          ))}
        </ul>
      ) : (
        <p>No connections found</p>
      )}
    </div>
  );
};


export default Cons;

