// Author: William Provost
// Version: 1.0.0
// Date: 2025-11-30
// Fileoverview: This program is a Shopping Cart Simulation in TS

// ask for number of items
const numItems = Number(prompt("Enter number of items: "));

// arrays
const itemNames: string[] = new Array(numItems);
const itemPrices: number[] = new Array(numItems);

// user input loop
for (let i = 0; i < numItems; i++) {
  const name = prompt(`Enter the name of item ${i + 1}: `) || "";
  const price = Number(prompt(`Enter the price of '${name}': `));

  itemNames[i] = name;
  itemPrices[i] = price;
}

// calculate subtotal
let subtotal = 0;
for (let i = 0; i < numItems; i++) {
  subtotal += itemPrices[i];
}

// discount
let discount = 0;
if (subtotal > 350) {
  discount = subtotal * 0.10;
}

const hst = (subtotal - discount) * 0.13;
const total = subtotal - discount + hst;

// output
console.log("\nYour shopping cart includes:", itemNames.join(", "));
console.log(`The total number of items is: ${numItems}\n`);

console.log(`The subtotal cost was $${subtotal.toFixed(2)}`);
console.log(`You are eligible for a discount of $${discount.toFixed(2)}`);
console.log(`The HST is $${hst.toFixed(2)}`);
console.log(`The total is $${total.toFixed(2)}\n`);

console.log("Done.");
