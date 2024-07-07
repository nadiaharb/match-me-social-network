import React, { useState, useEffect } from "react";
import axios from "../axiosConfig"

import { REACT_SERVER, GO_SERVER } from '../config';

const AllUsers = () => {
    const [users, setUsers] = useState([]);
    console.log()
    useEffect(() => {
        // This is triggering errors fetching users now since I played with main.go routes.!!
        axios.get(`${GO_SERVER}/api/users/`)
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