import React, {useEffect,useState} from 'react';
//import axios from 'axios';
import axios from "../axiosConfig"
import { useParams } from 'react-router-dom';
import { REACT_SERVER, GO_SERVER } from '../config';


const Blacklist =()=>{
    const [currentUserId, setCurrentUserId]="1" //should be logged user
    const { userId: paramUserId } = useParams();
    const [blacklisted, setBlacklisted]=useState(null)
    // If userId is not present in URL, set it to a default value
    const userId = paramUserId || currentUserId;
    useEffect (()=>{
        const fetchUserData=(async()=>{
           try{
            const response= await axios.get(`${GO_SERVER}/blacklist`)
            setBlacklisted(response.data)
           // console.log(response.data)   
        }catch (error){
            console.error('Error fetching user blacklist data:', error);
           }
        })
        fetchUserData()
    }, [userId])
    const handleRequest = async (blacklistedUserId, action) => {
        
        try {

            const response = await axios.put(`${GO_SERVER}/api/users/${userId}/blacklist`, {
                blacklistedUserId: blacklistedUserId,
               action: action
            });
           // alert('Data sent successfully');
            const updatedResponse = await axios.get(`${GO_SERVER}/blacklist`)
           setBlacklisted(updatedResponse.data);
        } catch (error) {
            console.error('Error sending request:', error);
        }
    };
    
    return (
        <div>
        <h1>Blacklist</h1>
        {blacklisted && blacklisted.blacklisted_ids !== null ? (
            blacklisted.blacklisted_users.map((user) => (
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
                                onClick={() => handleRequest(user.ID,"delete")}
                                value={user.ID} 
                            >
                                Delete
                            </button>
                        </div>
                    )}
                </div>
            ))
        ) : (
            <p>Blacklist is empty</p>
        )}
    </div>

    )
}


export default Blacklist