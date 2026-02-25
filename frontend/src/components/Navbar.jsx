import React from "react";
import { Link } from "react-router-dom";
import { useCart } from "../context/CartContext";

const Navbar = () => {
  const { cart } = useCart();

  return (
    <nav className="navbar">
      <h2>Mini E-Commerce</h2>

      <div className="nav-links">
        <Link to="/">Products</Link>
        <Link to="/cart">
          Cart <span className="cart-badge">{cart.length}</span>
        </Link>
        <Link to="/checkout">Checkout</Link>
      </div>
    </nav>
  );
};

export default Navbar;