import axios from "axios";

const BASE_URL = "https://twpc6j9le4.execute-api.eu-north-1.amazonaws.com/prod";

export const getProducts = () => axios.get(`${BASE_URL}/products`);

export const getCart = () => axios.get(`${BASE_URL}/cart`);

export const addToCart = (product) =>
  axios.post(`${BASE_URL}/cart`, product);

export const checkout = () =>
  axios.post(`${BASE_URL}/checkout`);