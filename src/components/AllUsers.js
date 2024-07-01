import React, { useState, useEffect } from "react";
import axios from 'axios';

//cant access .env vars from here at the moment/ GO_SERVER and REACT_SERVER vars should be retrieved from .env
const GO_SERVER="http://localhost:8080"
const REACT_SERVER="http://localhost:3000"
const AllUsers = () => {
    const [users, setUsers] = useState([]);
    console.log()
    useEffect(() => {
        
        axios.get(`${GO_SERVER}/api/users`)
            .then(response => {
                setUsers(response.data);
                
            })
            .catch(error => {
                console.error('Error fetching users:', error);
            });
    }, []);

    return (
        <div>
            <h1>All Users</h1>
            <ul>
                {users.map(user => (
                     <li key={user.ID}>
                     <div><a href={`${REACT_SERVER}/users/${user.ID}`} rel="noopener noreferrer">
                                ID: {user.ID}
                            </a>
                       </div>
                     <div>Name: {user.Name}</div>
                     <div>
                     Profile Picture: <img src={`${GO_SERVER}${user.ProfilePicture}`} alt="Profile" style={{ maxWidth: '100px', maxHeight: '100px' }} />
                        </div>
                     <div>About Me: {user.AboutMe}</div>
                    
                 </li>
                ))}
            </ul>
        </div>
    );
}

export default AllUsers;