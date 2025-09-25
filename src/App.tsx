import { useState } from 'react';
import Gamelayout from "./components/Game"

function App() {

  const [logged, setLogged] = useState<boolean>(false);

  return (
    <div>
        <Gamelayout />
    </div>
  )
}

export default App
