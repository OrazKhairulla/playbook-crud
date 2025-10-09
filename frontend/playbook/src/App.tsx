import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { HomePage } from "./pages/Home"
import { PlaybooksPage }from './pages/Playbooks';


function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path='/' element={<HomePage/>}/>
        <Route path='/playbooks' element={<PlaybooksPage/>}/>
      </Routes>
    </BrowserRouter>

  )
}

export default App
