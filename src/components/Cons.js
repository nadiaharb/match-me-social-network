import React, {useState, useEffect} from 'react';
import axios from 'axios';
import { useParams } from 'react-router-dom';

const GO_SERVER="http://localhost:8080"
const REACT_SERVER="http://localhost:3000"

const Cons=()=>{
    const [currentUserId, setCurrentUserId]=useState(null)
    const [userConnections, setUserConnections]= useState(null)
    const { userId } = useParams();
    useEffect(()=>{
        const fetchUserData=(async()=>{
          try{
               // Simulating current user ID from headers
            const currentUserIdFromHeader = "1";
            setCurrentUserId(currentUserIdFromHeader)
       const response=await axios.get(`${GO_SERVER}/api/users/${userId}/fullcons`)
         setUserConnections(response.data) 
         
    }catch (error){
            console.error('Error fetching user recommendations data:', error);

          }
        })
        fetchUserData()
    }, [userId])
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
                      {currentUserId==userId ?(
                        <button>Remove Connection</button>
                      ):(
                        <p></p>
                      )}
                  </li>
              ))}
          </ul>
        ):(
            <p>U dont have any connections</p>
        )}
        
    </div>
    )
}

export default Cons