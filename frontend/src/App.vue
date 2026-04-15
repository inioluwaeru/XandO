<script setup>
import { ref, onMounted } from 'vue'

const board = ref(Array(9).fill(""))
const isXTurn = ref(true)
const socket = ref(null)
const playerSymbol = ref("") // Tracks if THIS browser is X or O

onMounted(() => {
  // Connect to our Go Backend
  socket.value = new WebSocket("ws://localhost:8080/ws")

  socket.value.onmessage = (event) => {
    const data = JSON.parse(event.data)
    
    // Update the game state from the server
    board.value = data.board
    isXTurn.value = data.isXTurn
  }
})

const makeMove = (index) => {
  // Only send move if the cell is empty
  if (board.value[index] === "") {
    socket.value.send(JSON.stringify({ index: index }))
  }
}
</script>

<template>
  <main>
    <h1>Go + Vue XandO</h1>
    <div class="status">
      <h2 :class="{ 'active': isXTurn }">Player X</h2>
      <h2 :class="{ 'active': !isXTurn }">Player O</h2>
    </div>

    <div class="board">
      <div 
        v-for="(cell, i) in board" 
        :key="i" 
        class="square" 
        @click="makeMove(i)"
      >
        <span :class="cell">{{ cell }}</span>
      </div>
    </div>
  </main>
</template>

<style scoped>
/* Basic styling to get the grid working */
.board {
  display: grid;
  grid-template-columns: repeat(3, 100px);
  grid-template-rows: repeat(3, 100px);
  gap: 5px;
  margin: 20px auto;
  width: 310px;
}
.square {
  background-color: #2c3e50;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 3rem;
  cursor: pointer;
  color: white;
}
.X { color: #42b883; } /* Vue Green */
.O { color: #646cff; } /* Vite Purple */
.status { display: flex; justify-content: space-around; }
.active { text-decoration: underline; color: #42b883; }
</style>
