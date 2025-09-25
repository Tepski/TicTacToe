const Login = () => {
    return (
        <div className="w-[50%] h-[50%] border-1 border-black/20 rounded-md shadow-md bg-[rgb(245,245,245)] shadow-black/20 p-4 flex flex-col justify-between">
            <input 
                placeholder="Enter Username" 
                className="px-2 py-2 w-full border-2 text-3xl border-black rounded-md text-center h-[50%] font-extrabold" 
            />

            <p className="w-full bg-orange-400 text-center font-bold text-gray-200 rounded-md py-2 text-2xl">{"Enter ->"}</p>
        </div>
    )
}

export default Login;
