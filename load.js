import http from "k6/http"
import {check,sleep} from "k6"
const url="http://app:8080/api/"
export const options={vus:8,duration:"30s",thresholds:{checks:["rate==1"],http_req_failed:["rate<0.01"],http_req_duration:["p(95)<500"]}}
export function setup(){
  const response=http.post(url+"session",JSON.stringify({Key:__ENV.AGENT_KEY}))
  if(response.status!==200)throw Error("Sign in failed")
  return response.json()
}
export default function(token){
  const response=http.get(url+"tickets",{headers:{Authorization:"Bearer "+token}})
  check(response,{"tickets listed":r=>r.status===200 && Array.isArray(r.json())})
  sleep(.25)
}