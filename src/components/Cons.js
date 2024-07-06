import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';


const Cons = () => {
  const [currentUserId, setCurrentUserId] = useState(null)
  const [userConnections, setUserConnections] = useState(null)
  const { userId } = useParams();
  useEffect(() => {
    const fetchUserData = (async () => {
      try {
        // Simulating current user ID from headers
        const currentUserIdFromHeader = "1";
        setCurrentUserId(currentUserIdFromHeader)
        const response = await axios.get(`${GO_SERVER}/api/users/${userId}/fullcons`)
        setUserConnections(response.data)

      } catch (error) {
        console.error('Error fetching user recommendations data:', error);

      }
    })
    fetchUserData()
  }, [userId])
  const handleDeleteConnection = async (connectedUserId) => {
    try {
      const response = await axios.put(`${GO_SERVER}/api/users/${userId}/connections`, {
        action: "delete",
        senderId: currentUserId,
        receiverId: connectedUserId
      })
      const updatedConnections = await axios.get(`${GO_SERVER}/api/users/${userId}/fullcons`)
      setUserConnections(updatedConnections.data)

    } catch (error) {
      console.error('Error sending request:', error);
    }
  }
  return (
    <div>
      <h1>Connections</h1>
      {userConnections ? (
        <ul>
          {userConnections.map((item, index) => (
            <li key={item.connected_user.ID}>
              <div><a href={`${REACT_SERVER}/users/${item.connected_user.ID}`} rel="noopener noreferrer">
                ID: {item.connected_user.ID}
              </a></div>
              <div>Name: {item.connected_user.Name}</div>
              <div>Profile Picture: <img src={`${GO_SERVER}${item.connected_user.ProfilePicture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} /></div>
              <div>About Me: {item.connected_user.AboutMe}</div>
              {currentUserId === userId ? (
                <button onClick={() => handleDeleteConnection(item.connected_user.ID)}>Remove Connection</button>
              ) : (
                <p></p>
              )}
            </li>
          ))}
        </ul>
      ) : (
        <p>U dont have any connections</p>
      )}

    </div>
  )
}

export default Cons