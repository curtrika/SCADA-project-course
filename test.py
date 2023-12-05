#!/usr/bin/env python3
# coding:utf-8

''' v2c.py '''

import sys
import time
import subprocess
from opcua import Client

URL = "opc.tcp://193.232.179.121:49875"
PATH_TO_VALUE_NODE = "ns=3;s=2C59479BA7Для симуляции_2"

class Node:
  id = ""
  value = ""
  description = ""

  def __init__(self, id, value, description):
    self.id = id
    self.value = value
    self.description = description


if __name__ == "__main__":
  client = Client(URL)
  try:
    client.connect()
    valueNode = client.get_node(PATH_TO_VALUE_NODE)
    valueNodeChildren = valueNode.get_children()
    NodeList = []
    
    while True:
      for child in valueNodeChildren:
        node = Node(child.get_browse_name(), str(child.get_value()), str(child.get_description()))
        NodeList.append(node)

      for node in NodeList:
        print("name:", node.id, end = ' ')
        print("value:", node.value, end = ' ')
        print("description:", node.description)

  finally:
    client.disconnect()


# #!/usr/bin/env python3
# # coding:utf-8
 
# ''' v2c.py '''
 
# URL = "opc.tcp://193.232.179.121:49875"
 
# RED     = "\033[01;31m"
# GREEN   = "\033[01;32m"
# BLUE    = "\033[01;34m"
# DEFAULT = "\033[00m"
 
# import sys
# import time
# import subprocess
# from opcua import Client
 
# if __name__ == "__main__":
#   client = Client(URL)
#   try:
#     client.connect()
#     object = client.get_objects_node()
#     childList = object.get_children()
#     for child in childList:
#       print(child)
#       if str(child.get_browse_name()) == "QualifiedName(3:Для симуляции)":
#         print('\n\n', child.get_browse_name())
#         values = child.get_children()
#         try:
#           for val in values:
#             print("name:", str(val.get_browse_name()), end = ' ')
#             print("value:", str(val.get_value()), end = ' ')
#             print("description:", str(val.get_description()))
#         except:
#           pass
#   finally:
#     client.disconnect()