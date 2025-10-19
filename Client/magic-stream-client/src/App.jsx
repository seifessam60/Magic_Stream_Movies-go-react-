import { Outlet, Route, Routes } from "react-router-dom";
import "./App.css";
import Header from "./components/header/Header";
import Home from "./components/home/Home";
import Register from "./components/register/Register";
import Login from "./components/login/Login";
import RequiredAuth from "./components/RequiredAuth";
import Recommended from "./components/recommended/Recommended";

function App() {
  return (
    <>
      <Header />
      <Routes path="/" element={<Outlet />}>
        <Route path="/" element={<Home />} />
        <Route path="/register" element={<Register />} />
        <Route path="/login" element={<Login />} />
        <Route element={<RequiredAuth />}>
          <Route path="/recommended" element={<Recommended />}></Route>
        </Route>
      </Routes>
    </>
  );
}

export default App;
