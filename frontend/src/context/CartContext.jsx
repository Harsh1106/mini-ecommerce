import React, { createContext, useContext, useState, useEffect } from "react";
import { getCart, addToCart, checkout } from "../services/api";

const CartContext = createContext();

// Custom Hook
export const useCart = () => {
  return useContext(CartContext);
};

export const CartProvider = ({ children }) => {
  const [cart, setCart] = useState([]);

  // Load Cart From Backend
  const loadCart = async () => {
    try {
      const res = await getCart();

      // Backend returns an array of CartItem
      const cartData = Array.isArray(res.data)
        ? res.data
        : [];

      setCart(cartData);
    } catch (error) {
      console.error("Error loading cart:", error);
      setCart([]);
    }
  };

  // Add Product To Cart
  const handleAddToCart = async (product) => {
    try {
      // Backend CartItem ONLY expects:
      // { productId, quantity }
      const cartItem = {
        productId: product.id,
        quantity: 1,
      };

      await addToCart(cartItem);

      // Reload cart after adding
      await loadCart();
    } catch (error) {
      console.error("Error adding to cart:", error);
    }
  };

  // Checkout
  const handleCheckout = async () => {
    try {
      await checkout();
      setCart([]);
      alert("Checkout successful!");
    } catch (error) {
      console.error("Checkout failed:", error);
    }
  };

  // Load cart on first render
  useEffect(() => {
    loadCart();
  }, []);

  return (
    <CartContext.Provider
      value={{
        cart,
        handleAddToCart,
        handleCheckout,
      }}
    >
      {children}
    </CartContext.Provider>
  );
};