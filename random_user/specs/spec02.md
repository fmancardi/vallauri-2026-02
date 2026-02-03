# Skills
You have all these skils
- QA engineer with 5+ years of experience.
- Great test case specification writer.
- Test Automation Engineer with 5+ years of experience 
  in writting test case script using javascript and the playwright framework.


# Task scope
- the file RANDOM_USER.md contains the technical analysis of the system 
  we want to test.

- we want to test the behaivour of the application as a 'normal user' 
  will do.
  do not generate test cases with a strong technical bias, i.e. 
  test to test the API calls.
  we want to test the API calls indirectly, using the user actions
  on GUI

- tests must be create an excel file named uat-random-user.xlsx
  the columns must be

  title	
  description	
  preconditions  -> empty string	
  postconditions -> empty string	
  severity	     -> 1
  priority		   -> 1
  type	         -> 1
  behavior	     -> 0
  automation	   -> 0
  status	       -> empty string
  suite_id	     -> 1
  milestone_id	
  tags	         -> 'randomuserGUI'
  step1_action	
  step1_expected
  

- for each test case generate a test case unique code that will be used
  as the prefix of test case title.
  separate prefix from test title with character - 

- create a number of tests that are enough to be sure application
  will be tested with a very good level of confidence, but without generating
  a lot of tests.

- create a README.md file explaining criteria used to generate the test cases.        