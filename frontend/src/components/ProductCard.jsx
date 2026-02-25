import React from "react";
import { useCart } from "../context/CartContext";

const ProductCard = ({ product }) => {
  const { handleAddToCart } = useCart();

  // Random placeholder image for demo
  const image = `https://picsum.photos/300/200?random=${product.id}`;

  return (
    <div className="card">
      <img src={image} alt={product.name} />
      <h4>{product.name}</h4>
      <p>₹{product.price}</p>
      <button
        className="btn"
        onClick={() => handleAddToCart(product)}
      >
        Add to Cart
      </button>
    </div>
  );
};

export default ProductCard;