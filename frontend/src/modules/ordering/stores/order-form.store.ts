import { createStore } from 'solid-js/store';
import { OrderItemFormState, StandardSizeKey } from '../types/order.types';

export const STANDARD_SIZES: StandardSizeKey[] = ['S', 'M', 'L', 'XL', '2XL'];

export function createInitialItem(): OrderItemFormState {
  return {
    id: Math.random().toString(36).substr(2, 9),
    product_type: 'Kaos Polo Bordir',
    fabric_type: 'Lacoste CVC 24s',
    fabric_color: 'Navy Blue',
    embellishment_type: 'bordir_komputer',
    size_quantities: {
      S: 10,
      M: 25,
      L: 20,
      XL: 5,
      '2XL': 0,
    },
    unit_price: 85000,
    notes: '',
  };
}

interface OrderFormState {
  customerId: string;
  deadline: string;
  notes: string;
  shippingFee: number;
  discountAmount: number;
  items: OrderItemFormState[];
}

const defaultDeadline = () => {
  const d = new Date();
  d.setDate(d.getDate() + 7);
  return d.toISOString().slice(0, 10);
};

const [orderForm, setOrderForm] = createStore<OrderFormState>({
  customerId: '',
  deadline: defaultDeadline(),
  notes: '',
  shippingFee: 0,
  discountAmount: 0,
  items: [createInitialItem()],
});

export const orderFormStore = {
  state: orderForm,

  setCustomerId: (id: string) => setOrderForm('customerId', id),
  setDeadline: (d: string) => setOrderForm('deadline', d),
  setNotes: (n: string) => setOrderForm('notes', n),
  setShippingFee: (fee: number) => setOrderForm('shippingFee', Math.max(0, fee)),
  setDiscountAmount: (discount: number) => setOrderForm('discountAmount', Math.max(0, discount)),

  addItem: () => {
    setOrderForm('items', (prev) => [...prev, createInitialItem()]);
  },

  removeItem: (index: number) => {
    if (orderForm.items.length <= 1) return;
    setOrderForm('items', (prev) => prev.filter((_, i) => i !== index));
  },

  updateItem: <K extends keyof OrderItemFormState>(index: number, field: K, value: OrderItemFormState[K]) => {
    setOrderForm('items', index, field, value);
  },

  updateSizeQty: (itemIndex: number, sizeKey: string, qty: number) => {
    const validQty = Math.max(0, isNaN(qty) ? 0 : qty);
    setOrderForm('items', itemIndex, 'size_quantities', sizeKey, validQty);
  },

  // Derived Calculations
  getItemTotalQty: (itemIndex: number): number => {
    const item = orderForm.items[itemIndex];
    if (!item || !item.size_quantities) return 0;
    return Object.values(item.size_quantities).reduce((acc, curr) => acc + (Number(curr) || 0), 0);
  },

  getItemSubtotal: (itemIndex: number): number => {
    const item = orderForm.items[itemIndex];
    if (!item) return 0;
    const qty = orderFormStore.getItemTotalQty(itemIndex);
    return qty * (item.unit_price || 0);
  },

  getItemsSubtotal: (): number => {
    return orderForm.items.reduce((sum, _, idx) => sum + orderFormStore.getItemSubtotal(idx), 0);
  },

  getGrandTotal: (): number => {
    const subtotal = orderFormStore.getItemsSubtotal();
    return Math.max(0, subtotal + orderForm.shippingFee - orderForm.discountAmount);
  },

  getDpTargetAmount: (): number => {
    return Math.round(orderFormStore.getGrandTotal() * 0.5);
  },

  reset: () => {
    setOrderForm({
      customerId: '',
      deadline: defaultDeadline(),
      notes: '',
      shippingFee: 0,
      discountAmount: 0,
      items: [createInitialItem()],
    });
  },
};
