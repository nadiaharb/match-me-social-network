import React, { createContext, useState, useEffect } from 'react';
import { GO_SERVER } from '../config';


// Create the auth context
const AuthContext = createContext();

const AuthProvider = ({ children }) => {
    // Auth state by default is false
    const [isAuthenticated, setIsAuthenticated] = useState(false);
    // setAuth sets auth state based on caller input. Rm this?
    const setAuth = (authState) => {
        setIsAuthenticated(authState);
    };
    // This side-effect is triggered when the component mounts. In otherwords, each time AuthContext wrapper is parsed (each navigation), we set authentication if cookie is valid
    useEffect(() => {
        // Check for the presence of the token cookie and validate it
        const checkAuth = async () => {
            const token = getCookie('token');
            if (token) {
                try {
                    const response = await fetch(GO_SERVER + '/api/validate-token', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        credentials: 'include',
                        body: JSON.stringify({ token }),
                    });
                    if (response.ok) {
                        setIsAuthenticated(true);
                    } else {
                        setIsAuthenticated(false);
                    }
                } catch (error) {
                    console.error('Error validating token:', error);
                    setIsAuthenticated(false);
                }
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
        <AuthContext.Provider value={{ isAuthenticated, setAuth }}>
            {children}
        </AuthContext.Provider>
    );
};

export { AuthContext, AuthProvider };