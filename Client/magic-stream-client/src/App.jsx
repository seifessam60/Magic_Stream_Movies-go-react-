import { Outlet, Route, Routes, useNavigate } from "react-router-dom";
import "./App.css";
import Header from "./components/header/Header";
import Home from "./components/home/Home";
import Register from "./components/register/Register";
import Login from "./components/login/Login";
import RequiredAuth from "./components/RequiredAuth";
import Recommended from "./components/recommended/Recommended";
import Review from "./components/review/Review";
import axiosClient from "./api/axiosConfig";
import useAuth from "./hooks/useAuth";
import StreamMovie from "./components/stream/StreamMovie";

function App() {
  const navigate = useNavigate();
  const { auth, setAuth } = useAuth();
  const updateMovieReview = (imdb_id) => {
    navigate(`/updatereview/${imdb_id}`);
  };
  const handleLogout = async () => {
    try {
      const response = await axiosClient.post("/logout", {
        user_id: auth.user_id,
      });
      console.log(response.data);
      setAuth(null);
      // localStorage.removeItem("user");
      console.log("User Logged Out");
    } catch (error) {
      console.error("Logout failed:", error);
    }
  };
  return (
    <>
      <Header handleLogout={handleLogout} />
      <Routes path="/" element={<Outlet />}>
        <Route
          path="/"
          element={<Home updateMovieReview={updateMovieReview} />}
        />
        <Route path="/register" element={<Register />} />
        <Route path="/login" element={<Login />} />
        <Route element={<RequiredAuth />}>
          <Route path="/recommended" element={<Recommended />}></Route>
          <Route path="/updatereview/:imdb_id" element={<Review />}></Route>
          <Route path="/stream/:yt_id" element={<StreamMovie />}></Route>
        </Route>
      </Routes>
    </>
  );
}

export default App;
