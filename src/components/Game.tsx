import Login from "./Login";
import TicTacToe from "./TicTacToe";

const GameLayout = () => {
    return (
        <div className="w-screen h-screen flex bg-gray-200 justify-center items-center">
            <div className="h-[80%] w-[80%] bg-white shadow-md shadow-black/60 rounded-lg flex justify-center items-center overflow-hidden">
               <div className="w-[30%] bg-gray-400 h-full"></div> 
               <div className="w-full bg-white h-full flex justify-center items-center">
                 <Login />
               </div> 
            </div>
        </div>
    )
}

export default GameLayout;
