docker run --name ephemeral -d -p 9091:8088 -p 9045:8043 -u root --network gateway-setups_ignition_network inductiveautomation/ignition:8.1.54 -n gatewayD -a localhost -h 9091 -s 9045 -n ephemeral
