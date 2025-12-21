wrk.method = "POST"
wrk.headers["Content-Type"] = "application/json"

-- CONFIGURATION
local BATCH_SIZE = 10  -- Sends 10 txs per HTTP request. Crucial for high TPS.
local lines = {}
local counter = 0

-- LOAD AMMO
function init(args)
   print("Loading ammo...")
   local file = io.open("ammo_optimized.txt", "r")
   if not file then error("Could not open ammo_optimized.txt") end
   
   for line in file:lines() do
      table.insert(lines, line)
   end
   file:close()
   print("Loaded " .. #lines .. " transactions. Ready.")
end

-- GENERATE REQUEST
request = function()
   local payload = "["
   
   for i = 1, BATCH_SIZE do
      counter = counter + 1
      if counter > #lines then counter = 1 end -- Loop back to start if we run out
      
      -- JSON-RPC format
      payload = payload .. string.format(
         '{"jsonrpc":"2.0","method":"eth_sendRawTransaction","params":["%s"],"id":%d},',
         lines[counter], counter
      )
   end
   
   -- Remove trailing comma and close array
   payload = payload:sub(1, -2) .. "]"
   
   return wrk.format(nil, nil, nil, payload)
end
