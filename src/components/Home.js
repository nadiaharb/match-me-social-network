import React, { useState, useContext } from 'react';
import '../css/app.css';  // We'll add some styles for this component
import { useNavigate } from 'react-router-dom';
import { AuthContext } from './AuthContext';

function Home() {
    const [isLogin, setIsLogin] = useState(true);
    const [error, setError] = useState('');
    const { setAuth } = useContext(AuthContext);
    const navigate = useNavigate();

}
export default Home;