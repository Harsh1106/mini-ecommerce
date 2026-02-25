import React from "react";
import { useCart } from "../context/CartContext";

const Checkout = () => {
  const { handleCheckout, cart } = useCart();

  const total = cart.reduce(
    (sum, item) => sum + item.price,
    0
  );

  return (
    <div className="container">
      <div className="checkout-box">
        <h2>Checkout</h2>
        <p>Total Amount: ₹{total}</p>
        <button
          className="btn"
          onClick={handleCheckout}
        >
          Confirm Checkout
        </button>
      </div>
    </div>
  );
};

export default Checkout;