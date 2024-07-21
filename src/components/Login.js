import React, { useState, useContext, useEffect } from 'react';
import '../css/login.css';  // We'll add some styles for this component
import { useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';
import { GO_SERVER } from '../config';


function Login() {
    const [isLogin, setIsLogin] = useState(true);
    const [password, setPassword] = useState('');
    const [email, setEmail] = useState('');
    const [error, setError] = useState('');
    const { setAuthState, authState } = useContext(AuthContext);
    const navigate = useNavigate();

    useEffect(() => {
        // Auto-redirect to login screen if valid token detected.
        if (authState.isAuthenticated) {
            navigate('/home')
        }
        console.log(`Auth state in Login:${authState.isAuthenticated}`);
    }, [authState, navigate]);

    const handleSubmit = async (event) => {
        event.preventDefault();
        setError('');
        try {
            const endpoint = isLogin ? 'login' : 'register';
            const response = await fetch(GO_SERVER + `/api/${endpoint}`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                credentials: 'include',
                body: JSON.stringify({ email, password }),
            });
            console.log(response.ok)
            if (response.ok) {
                const data = await response.json()
                if (isLogin) {
                    console.log("Login succesful!")
                    console.log("UserID: ", data.userID)
                    setAuthState({
                        isAuthenticated: true,
                        userID: data.userID,
                        isLoading: false
                    });
                    navigate('/home');
                } else {
                    setIsLogin(true);
                }
            } else {
                const data = await response.json();
                setError(data.error || `${isLogin ? 'Login' : 'Registration'} failed`);
            }
        } catch (err) {
            console.error("Detailed error:", err);
            setError('Something went wrong. Please try again later.');
        }
    };

    return (
        <div className='login-main-container'>
           <div className='login-img'>
        <img 
                        src="http://localhost:8080/public/static/media/logo.png" 
                        alt="Logo" 
                        
                    />
        </div>
        <div className="login-container">
            <h2 className='login-h2'>{isLogin ? 'Login' : 'Register'}</h2>
            {error && <p className="error">{error}</p>}
            <form onSubmit={handleSubmit}>
                <div className="form-group">
                    
                    <input
                        type="email"
                        id="email"
                        placeholder='Email'
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                        required
                    />
                   
                </div>
                <div className="form-group">
                   
                    <input
                        type="password"
                        id="password"
                        placeholder='Password'
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                        required
                    />
                   
                </div>
                <button type="submit" className="login-button">{isLogin ? 'Log in' : 'Register'}</button>
            </form>
            <div className="separator">
    <span>OR</span>
</div>
            <button className='switch-btn' onClick={() => setIsLogin(!isLogin)}>
                {isLogin ? 'Switch to Register' : 'Switch to Login'}
            </button>
        </div>
       
        </div>       
    );
}

export default Login;