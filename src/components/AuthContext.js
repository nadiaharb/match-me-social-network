import React, { createContext, useState, useEffect } from 'react';
import { GO_SERVER } from '../config';


// Create the auth context
const AuthContext = createContext();

const AuthProvider = ({ children }) => {
   
    // Auth state by default is false
    const [isAuthenticated, setIsAuthenticated] = useState(false);
    const [userID, setUserID] = useState(null);  // Add this line
    // setAuth sets auth state based on caller input. Rm this?
    const setAuth = (authState, id = null) => {
        setIsAuthenticated(authState);
        setUserID(userID);
    };
    // This side-effect is triggered when the component mounts. In otherwords, each time AuthContext wrapper is parsed (each navigation), we set authentication if cookie is valid
    useEffect(() => {
        // Check for the presence of the token cookie and validate it
        const checkAuth = async () => {
            try {
                const response = await fetch(GO_SERVER + '/me', {
                    method: 'GET',
                    credentials: 'include', // This ensures cookies are sent with the request
                });
                console.log(response)
                if (response.ok) {
                    const data = await response.json();
                    console.log(`UserID data: ${data.ID}`)
                    setIsAuthenticated(true);
                    setUserID(data.ID);
                } else {
                    setIsAuthenticated(false);
                    setUserID(null);
                }
            } catch (error) {
                console.error('Error validating token:', error);
                setIsAuthenticated(false);
                setUserID(null);
            }
        };

        checkAuth();
    }, []);


    const getCookie = (name) => {
        const value = `; ${document.cookie}`;
        const parts = value.split(`; ${name}=`);
        if (parts.length === 2) return parts.pop().split(';').shift();
    };

    return (
        <AuthContext.Provider value={{ isAuthenticated, setAuth, userID }}>
            {children}
        </AuthContext.Provider>
    );
};

export { AuthContext, AuthProvider };